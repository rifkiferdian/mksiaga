package cctv

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"mksiaga/internal/storescope"
)

type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) References(ctx context.Context, kind string) ([]Reference, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT r.id,r.store_id,r.kind,r.code,r.name,COALESCE(r.ip_address,''),COALESCE(r.description,''),s.name FROM cctv_references r JOIN stores s ON s.id=r.store_id AND s.deleted_at IS NULL WHERE (?='' OR r.kind=?) AND `+storescope.Clause(ctx, "r.store_id")+` ORDER BY s.name,r.kind,r.name`, kind, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Reference
	for rows.Next() {
		var item Reference
		if err = rows.Scan(&item.ID, &item.StoreID, &item.Kind, &item.Code, &item.Name, &item.IPAddress, &item.Description, &item.StoreName); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
func (r *Repository) SaveReference(ctx context.Context, item Reference) error {
	valid, err := storescope.ValidStore(ctx, r.db, item.StoreID)
	if err != nil {
		return err
	}
	if !valid {
		return errInvalid
	}
	if item.ID == 0 {
		_, err = r.db.ExecContext(ctx, `INSERT INTO cctv_references(store_id,kind,code,name,ip_address,description) VALUES(?,?,?,?,NULLIF(?,''),NULLIF(?,''))`, item.StoreID, item.Kind, item.Code, item.Name, item.IPAddress, item.Description)
	} else {
		// Store and kind are immutable once created, including for administrators.
		var id uint64
		err = r.db.QueryRowContext(ctx, `SELECT id FROM cctv_references WHERE id=? AND store_id=? AND kind=? AND `+storescope.Clause(ctx, "store_id"), item.ID, item.StoreID, item.Kind).Scan(&id)
		if err != nil {
			return err
		}
		_, err = r.db.ExecContext(ctx, `UPDATE cctv_references SET code=?,name=?,ip_address=NULLIF(?,''),description=NULLIF(?,'') WHERE id=? AND store_id=? AND kind=? AND `+storescope.Clause(ctx, "store_id"), item.Code, item.Name, item.IPAddress, item.Description, item.ID, item.StoreID, item.Kind)
	}
	return err
}
func (r *Repository) DeleteReference(ctx context.Context, kind string, id uint64) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM cctv_references WHERE id=? AND kind=? AND `+storescope.Clause(ctx, "store_id"), id, kind)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

const detailSelect = `SELECT k.id,k.store_id,k.area_id,k.code,k.name,s.name,a.name,
 COALESCE(d.floor_id,0),COALESCE(d.type_id,0),COALESCE(d.server_id,0),COALESCE(d.security_id,0),
 COALESCE(d.ip_address,''),COALESCE(CAST(d.channel AS CHAR),''),COALESCE(d.direction,''),COALESCE(d.location,''),COALESCE(d.new_name,''),COALESCE(d.brand_model,''),
 COALESCE(d.operation_mode,'24H'),COALESCE(d.schedule_notes,''),COALESCE(d.actual_status,'UNKNOWN'),COALESCE(d.notes,''),
 COALESCE(f.name,''),COALESCE(t.name,''),COALESCE(sv.name,''),COALESCE(sv.ip_address,''),COALESCE(sec.name,''),(d.camera_id IS NOT NULL)
 FROM master_kamera k JOIN stores s ON s.id=k.store_id AND s.deleted_at IS NULL
 JOIN master_area a ON a.id=k.area_id AND a.store_id=k.store_id
 LEFT JOIN cctv_camera_details d ON d.camera_id=k.id AND d.store_id=k.store_id
 LEFT JOIN cctv_references f ON f.id=d.floor_id
 LEFT JOIN cctv_references t ON t.id=d.type_id
 LEFT JOIN cctv_references sv ON sv.id=d.server_id
 LEFT JOIN cctv_references sec ON sec.id=d.security_id WHERE `

type scanner interface{ Scan(...any) error }

func scanDetail(row scanner) (Detail, error) {
	var d Detail
	err := row.Scan(&d.CameraID, &d.StoreID, &d.AreaID, &d.Code, &d.Name, &d.StoreName, &d.AreaName, &d.FloorID, &d.TypeID, &d.ServerID, &d.SecurityID, &d.IPAddress, &d.Channel, &d.Direction, &d.Location, &d.NewName, &d.BrandModel, &d.OperationMode, &d.ScheduleNotes, &d.ActualStatus, &d.Notes, &d.FloorName, &d.TypeName, &d.ServerName, &d.ServerIP, &d.SecurityName, &d.HasDetails)
	return d, err
}
func (r *Repository) Cameras(ctx context.Context) ([]Detail, error) {
	rows, err := r.db.QueryContext(ctx, detailSelect+storescope.Clause(ctx, "k.store_id")+` ORDER BY s.name,k.code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Detail
	for rows.Next() {
		item, err := scanDetail(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
func (r *Repository) Camera(ctx context.Context, id uint64) (Detail, error) {
	return scanDetail(r.db.QueryRowContext(ctx, detailSelect+`k.id=? AND `+storescope.Clause(ctx, "k.store_id"), id))
}

func (r *Repository) SaveDetails(ctx context.Context, d Detail) (uint64, error) {
	if !storescope.Allows(ctx, d.StoreID) {
		return 0, sql.ErrNoRows
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if d.CameraID == 0 {
		var area uint64
		err = tx.QueryRowContext(ctx, `SELECT a.id FROM master_area a JOIN stores s ON s.id=a.store_id AND s.deleted_at IS NULL WHERE a.id=? AND a.store_id=? FOR UPDATE`, d.AreaID, d.StoreID).Scan(&area)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errInvalid
		}
		if err != nil {
			return 0, err
		}
		res, e := tx.ExecContext(ctx, `INSERT INTO master_kamera(store_id,area_id,code,name,status) VALUES(?,?,?,?,'active')`, d.StoreID, d.AreaID, d.Code, d.Name)
		if e != nil {
			return 0, e
		}
		id, e := res.LastInsertId()
		if e != nil {
			return 0, e
		}
		d.CameraID = uint64(id)
	} else {
		var store uint64
		err = tx.QueryRowContext(ctx, `SELECT store_id FROM master_kamera WHERE id=? AND store_id=? FOR UPDATE`, d.CameraID, d.StoreID).Scan(&store)
		if err != nil {
			return 0, err
		}
	}
	for _, ref := range []struct {
		kind string
		id   uint64
	}{{"floors", d.FloorID}, {"camera-types", d.TypeID}, {"servers", d.ServerID}, {"security-levels", d.SecurityID}} {
		if ref.id == 0 {
			continue
		}
		var id uint64
		err = tx.QueryRowContext(ctx, `SELECT id FROM cctv_references WHERE id=? AND store_id=? AND kind=? FOR UPDATE`, ref.id, d.StoreID, ref.kind).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errInvalid
		}
		if err != nil {
			return 0, err
		}
	}
	var exists bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM cctv_camera_details WHERE camera_id=? AND store_id=?)`, d.CameraID, d.StoreID).Scan(&exists)
	if err != nil {
		return 0, err
	}
	args := []any{d.FloorID, d.TypeID, d.ServerID, d.SecurityID, d.IPAddress, d.Channel, d.Direction, d.Location, d.NewName, d.BrandModel, d.OperationMode, d.ScheduleNotes, d.ActualStatus, d.Notes, d.CameraID, d.StoreID}
	if exists {
		_, err = tx.ExecContext(ctx, `UPDATE cctv_camera_details SET floor_id=NULLIF(?,0),type_id=NULLIF(?,0),server_id=NULLIF(?,0),security_id=NULLIF(?,0),ip_address=NULLIF(?,''),channel=NULLIF(?,''),direction=NULLIF(?,''),location=?,new_name=?,brand_model=?,operation_mode=?,schedule_notes=?,actual_status=?,notes=NULLIF(?,'') WHERE camera_id=? AND store_id=?`, args...)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO cctv_camera_details(floor_id,type_id,server_id,security_id,ip_address,channel,direction,location,new_name,brand_model,operation_mode,schedule_notes,actual_status,notes,camera_id,store_id) VALUES(NULLIF(?,0),NULLIF(?,0),NULLIF(?,0),NULLIF(?,0),NULLIF(?,''),NULLIF(?,''),NULLIF(?,''),?,?,?,?,?,?,NULLIF(?,''),?,?)`, args...)
	}
	if err != nil {
		return 0, fmt.Errorf("save CCTV details: %w", err)
	}
	return d.CameraID, tx.Commit()
}
