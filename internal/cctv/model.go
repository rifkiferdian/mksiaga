package cctv

type Reference struct {
	ID, StoreID                                         uint64
	Kind, Code, Name, IPAddress, Description, StoreName string
}

type Option struct{ Value, Label string }

var Directions = []Option{{"UTARA", "Utara"}, {"TIMUR_LAUT", "Timur Laut"}, {"TIMUR", "Timur"}, {"TENGGARA", "Tenggara"}, {"SELATAN", "Selatan"}, {"BARAT_DAYA", "Barat Daya"}, {"BARAT", "Barat"}, {"BARAT_LAUT", "Barat Laut"}}
var Operations = []Option{{"24H", "24 jam"}, {"BUSINESS_HOURS", "Jam operasional"}, {"CUSTOM", "Jadwal khusus"}}
var Statuses = []Option{{"UNKNOWN", "Belum diketahui"}, {"ONLINE", "Online"}, {"OFFLINE", "Offline"}, {"ISSUE", "Gangguan"}, {"INACTIVE", "Nonaktif"}}

var titles = map[string]string{"floors": "Lantai", "camera-types": "Jenis Kamera", "servers": "Server / NVR", "security-levels": "Tingkat Keamanan"}
var descriptions = map[string]string{
	"floors":          "Atur lantai pada setiap store, seperti Basement, L1, L2, dan Rooftop.",
	"camera-types":    "Kelola jenis kamera seperti Dome, Bullet, PTZ, dan Fisheye.",
	"servers":         "Catat server atau NVR beserta IP dan lokasi penempatannya pada setiap store.",
	"security-levels": "Tentukan kategori seperti SS, HS, dan Standard beserta definisi penggunaannya. Ring pengamanan tidak disamakan dengan tingkat keamanan.",
}

type Detail struct {
	CameraID, StoreID, AreaID                                    uint64
	FloorID, TypeID, ServerID, SecurityID                        uint64
	Code, Name, StoreName, AreaName                              string
	IPAddress, Channel, Direction, Location, NewName, BrandModel string
	OperationMode, ScheduleNotes, ActualStatus, Notes            string
	FloorName, TypeName, ServerName, ServerIP, SecurityName      string
	HasDetails                                                   bool
}

func label(options []Option, value string) string {
	for _, item := range options {
		if item.Value == value {
			return item.Label
		}
	}
	return "Belum ditentukan"
}
func (d Detail) DirectionLabel() string { return label(Directions, d.Direction) }
func (d Detail) OperationLabel() string { return label(Operations, d.OperationMode) }
func (d Detail) StatusLabel() string    { return label(Statuses, d.ActualStatus) }
