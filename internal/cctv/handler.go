package cctv

import (
	"database/sql"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"mksiaga/internal/auth"
	"mksiaga/internal/camera"
	"mksiaga/internal/navigation"
	"mksiaga/internal/storescope"
)

var errInvalid = errors.New("invalid CCTV input")
var codePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9._-]{1,49}$`)

type Handler struct {
	appName    string
	repo       *Repository
	navigation *navigation.Service
}

func NewHandler(appName string, db *sql.DB, nav *navigation.Service) *Handler {
	return &Handler{appName, NewRepository(db), nav}
}

func (h *Handler) Settings(c *gin.Context) {
	user, _ := auth.CurrentUser(c)
	menus, err := h.navigation.Menus(c.Request.Context(), user, "")
	if err != nil {
		h.fail(c, err)
		return
	}
	tabs := navigation.CCTVSettingsTabs(menus)
	if len(tabs) == 0 {
		c.Redirect(http.StatusSeeOther, "/errors/403")
		return
	}
	c.Redirect(http.StatusSeeOther, tabs[0].URL)
}

func (h *Handler) render(c *gin.Context, page, key string, data gin.H, status int) {
	user, _ := auth.CurrentUser(c)
	menus, err := h.navigation.Menus(c.Request.Context(), user, key)
	if err != nil {
		h.fail(c, err)
		return
	}
	token, err := auth.CSRFToken(c)
	if err != nil {
		h.fail(c, err)
		return
	}
	data["AppName"], data["Section"], data["IsDashboard"], data["Authenticated"] = h.appName, "Manajemen CCTV", true, true
	data["UserName"], data["UserInitials"], data["StoreName"], data["RoleName"] = user.Name, "CC", user.StoreName, user.RoleName
	data["Menus"], data["CSRFToken"] = menus, token
	data["CCTVSettingsTabs"] = navigation.CCTVSettingsTabs(menus)
	if c.Query("success") == "saved" {
		data["SuccessMessage"] = "Data CCTV berhasil disimpan."
	}
	if c.Query("success") == "deleted" {
		data["SuccessMessage"] = "Data pendukung berhasil dihapus."
	}
	if msg := c.Query("error"); msg != "" {
		data["ErrorMessage"] = errorMessages[msg]
	}
	c.HTML(status, "cctv/"+page+".html", data)
}

var errorMessages = map[string]string{
	"invalid":   "Periksa data, format IP, dan pilihan store. Seluruh pilihan harus berasal dari store yang sama.",
	"duplicate": "Kode, IP kamera, atau channel pada server tersebut sudah digunakan. Data sebelumnya tetap tersimpan.",
	"in-use":    "Data masih digunakan kamera dan tidak dapat dihapus.",
	"not-found": "Data tidak ditemukan atau berada di luar akses store Anda.",
	"csrf":      "Sesi form berakhir. Muat ulang halaman lalu coba lagi.",
	"failed":    "Data belum berhasil disimpan. Silakan coba lagi.",
}

func errorCode(err error) string {
	if errors.Is(err, errInvalid) {
		return "invalid"
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "not-found"
	}
	var e *mysql.MySQLError
	if errors.As(err, &e) {
		if e.Number == 1062 {
			return "duplicate"
		}
		if e.Number == 1451 {
			return "in-use"
		}
		if e.Number == 1452 {
			return "invalid"
		}
	}
	slog.Error("CCTV operation failed", "error", err)
	return "failed"
}
func (h *Handler) fail(c *gin.Context, err error) {
	slog.Error("CCTV page failed", "error", err)
	c.Redirect(http.StatusSeeOther, "/errors/500")
}
func uintValue(s string) uint64              { v, _ := strconv.ParseUint(s, 10, 64); return v }
func text(c *gin.Context, key string) string { return strings.TrimSpace(c.PostForm(key)) }
func validText(s string, max int) bool       { return utf8.RuneCountInString(s) <= max }
func validOption(options []Option, value string) bool {
	for _, o := range options {
		if o.Value == value {
			return true
		}
	}
	return false
}
func normalizeIP(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	ip := net.ParseIP(value)
	if ip == nil {
		return "", errInvalid
	}
	return ip.String(), nil
}

func (h *Handler) References(c *gin.Context) {
	kind := c.Param("kind")
	title, ok := titles[kind]
	if !ok {
		c.Redirect(http.StatusSeeOther, "/errors/404")
		return
	}
	items, err := h.repo.References(c.Request.Context(), kind)
	if err != nil {
		h.fail(c, err)
		return
	}
	stores, err := storescope.Stores(c.Request.Context(), h.repo.db)
	if err != nil {
		h.fail(c, err)
		return
	}
	data := gin.H{"Title": title, "Kind": kind, "Description": descriptions[kind], "References": items, "Stores": stores, "Item": Reference{Kind: kind}}
	if id := c.Query("edit"); id != "" {
		found := false
		for _, item := range items {
			if item.ID == uintValue(id) {
				data["Item"] = item
				found = true
				break
			}
		}
		if !found {
			c.Redirect(http.StatusSeeOther, "/errors/404")
			return
		}
	}
	h.render(c, "references", "cctv-"+kind, data, http.StatusOK)
}
func (h *Handler) SaveReference(c *gin.Context) {
	kind := c.Param("kind")
	if _, ok := titles[kind]; !ok {
		c.Redirect(http.StatusSeeOther, "/errors/404")
		return
	}
	path := "/cctv/references/" + kind
	if !auth.ValidCSRF(c, c.PostForm("csrf_token")) {
		c.Redirect(http.StatusSeeOther, path+"?error=csrf")
		return
	}
	item := Reference{ID: uintValue(c.Param("id")), Kind: kind, StoreID: uintValue(c.PostForm("store_id")), Code: strings.ToUpper(text(c, "code")), Name: text(c, "name"), Description: text(c, "description")}
	var err error
	if kind == "servers" {
		item.IPAddress, err = normalizeIP(text(c, "ip_address"))
		if item.IPAddress == "" {
			err = errInvalid
		}
	}
	if item.StoreID == 0 || !codePattern.MatchString(item.Code) || item.Name == "" || !validText(item.Name, 150) || !validText(item.Description, 2000) {
		err = errInvalid
	}
	if c.Param("id") != "" && item.ID == 0 {
		err = errInvalid
	}
	if err == nil {
		err = h.repo.SaveReference(c.Request.Context(), item)
	}
	if err != nil {
		suffix := "?error=" + errorCode(err)
		if item.ID > 0 {
			suffix += "&edit=" + strconv.FormatUint(item.ID, 10)
		}
		c.Redirect(http.StatusSeeOther, path+suffix)
		return
	}
	c.Redirect(http.StatusSeeOther, path+"?success=saved")
}
func (h *Handler) DeleteReference(c *gin.Context) {
	kind := c.Param("kind")
	if _, ok := titles[kind]; !ok {
		c.Redirect(http.StatusSeeOther, "/errors/404")
		return
	}
	path := "/cctv/references/" + kind
	if !auth.ValidCSRF(c, c.PostForm("csrf_token")) {
		c.Redirect(http.StatusSeeOther, path+"?error=csrf")
		return
	}
	err := h.repo.DeleteReference(c.Request.Context(), kind, uintValue(c.Param("id")))
	if err != nil {
		c.Redirect(http.StatusSeeOther, path+"?error="+errorCode(err))
		return
	}
	c.Redirect(http.StatusSeeOther, path+"?success=deleted")
}
func (h *Handler) Inventory(c *gin.Context) {
	items, err := h.repo.Cameras(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	stores, err := storescope.Stores(c.Request.Context(), h.repo.db)
	if err != nil {
		h.fail(c, err)
		return
	}
	detailed, online, issue := 0, 0, 0
	for _, d := range items {
		if d.HasDetails {
			detailed++
		}
		if d.ActualStatus == "ONLINE" {
			online++
		}
		if d.ActualStatus == "OFFLINE" || d.ActualStatus == "ISSUE" {
			issue++
		}
	}
	h.render(c, "inventory", "cctv-cameras", gin.H{"Title": "Kamera CCTV", "Cameras": items, "Stores": stores, "Total": len(items), "Detailed": detailed, "Online": online, "Issue": issue, "Statuses": Statuses}, http.StatusOK)
}
func (h *Handler) CameraForm(c *gin.Context) {
	d := Detail{OperationMode: "24H", ActualStatus: "UNKNOWN"}
	if c.Param("id") != "" {
		var err error
		d, err = h.repo.Camera(c.Request.Context(), uintValue(c.Param("id")))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.Redirect(http.StatusSeeOther, "/errors/404")
			} else {
				h.fail(c, err)
			}
			return
		}
	}
	h.cameraForm(c, d, "", http.StatusOK)
}
func (h *Handler) cameraForm(c *gin.Context, d Detail, message string, status int) {
	refs, err := h.repo.References(c.Request.Context(), "")
	if err != nil {
		h.fail(c, err)
		return
	}
	stores, err := storescope.Stores(c.Request.Context(), h.repo.db)
	if err != nil {
		h.fail(c, err)
		return
	}
	areas, err := camera.NewRepository(h.repo.db).Areas(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	grouped := map[string][]Reference{}
	for _, item := range refs {
		grouped[item.Kind] = append(grouped[item.Kind], item)
	}
	title := "Tambah Kamera CCTV"
	if d.CameraID > 0 {
		title = "Detail Kamera CCTV"
	}
	h.render(c, "form", "cctv-cameras", gin.H{"Title": title, "Item": d, "Stores": stores, "Areas": areas, "Floors": grouped["floors"], "Types": grouped["camera-types"], "Servers": grouped["servers"], "SecurityLevels": grouped["security-levels"], "Directions": Directions, "Operations": Operations, "Statuses": Statuses, "ErrorMessage": message}, status)
}
func validateDetail(d Detail) (Detail, error) {
	var err error
	d.IPAddress, err = normalizeIP(d.IPAddress)
	if err != nil {
		return d, err
	}
	if d.StoreID == 0 || !validText(d.Location, 255) || !validText(d.NewName, 150) || !validText(d.BrandModel, 150) || !validText(d.ScheduleNotes, 500) || !validText(d.Notes, 2000) {
		return d, errInvalid
	}
	if d.CameraID == 0 && (!codePattern.MatchString(d.Code) || d.Name == "" || !validText(d.Name, 150) || d.AreaID == 0) {
		return d, errInvalid
	}
	if d.Direction != "" && !validOption(Directions, d.Direction) {
		return d, errInvalid
	}
	if !validOption(Operations, d.OperationMode) || !validOption(Statuses, d.ActualStatus) {
		return d, errInvalid
	}
	if d.OperationMode != "24H" && d.ScheduleNotes == "" {
		return d, errInvalid
	}
	if d.Channel != "" {
		n, e := strconv.ParseUint(d.Channel, 10, 16)
		if e != nil || n == 0 || d.ServerID == 0 {
			return d, errInvalid
		}
		d.Channel = strconv.FormatUint(n, 10)
	}
	return d, nil
}
func (h *Handler) SaveCamera(c *gin.Context) {
	if !auth.ValidCSRF(c, c.PostForm("csrf_token")) {
		c.Redirect(http.StatusSeeOther, "/cctv/cameras?error=csrf")
		return
	}
	d := Detail{CameraID: uintValue(c.Param("id")), StoreID: uintValue(c.PostForm("store_id")), AreaID: uintValue(c.PostForm("area_id")), Code: strings.ToUpper(text(c, "code")), Name: text(c, "name"), FloorID: uintValue(c.PostForm("floor_id")), TypeID: uintValue(c.PostForm("type_id")), ServerID: uintValue(c.PostForm("server_id")), SecurityID: uintValue(c.PostForm("security_id")), IPAddress: text(c, "ip_address"), Channel: text(c, "channel"), Direction: text(c, "direction"), Location: text(c, "location"), NewName: text(c, "new_name"), BrandModel: text(c, "brand_model"), OperationMode: text(c, "operation_mode"), ScheduleNotes: text(c, "schedule_notes"), ActualStatus: text(c, "actual_status"), Notes: text(c, "notes")}
	if c.Param("id") != "" {
		original, err := h.repo.Camera(c.Request.Context(), d.CameraID)
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/cctv/cameras?error="+errorCode(err))
			return
		}
		d.StoreID, d.AreaID, d.Code, d.Name, d.StoreName, d.AreaName = original.StoreID, original.AreaID, original.Code, original.Name, original.StoreName, original.AreaName
	}
	normalized, err := validateDetail(d)
	if err == nil {
		_, err = h.repo.SaveDetails(c.Request.Context(), normalized)
	}
	if err != nil {
		h.cameraForm(c, d, errorMessages[errorCode(err)], http.StatusUnprocessableEntity)
		return
	}
	c.Redirect(http.StatusSeeOther, "/cctv/cameras?success=saved")
}
func (h *Handler) Options(c *gin.Context) {
	h.render(c, "options", "cctv-options", gin.H{"Title": "Referensi Pilihan CCTV", "Directions": Directions, "Operations": Operations, "Statuses": Statuses}, http.StatusOK)
}
