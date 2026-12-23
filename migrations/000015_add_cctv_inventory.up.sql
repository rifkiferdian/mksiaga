-- Additive inventory: existing cameras, names, areas and reports are preserved.
ALTER TABLE master_kamera ADD UNIQUE KEY kamera_store_identity (store_id,id);

CREATE TABLE cctv_references (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
 store_id BIGINT UNSIGNED NOT NULL,
 kind ENUM('floors','camera-types','servers','security-levels') NOT NULL,
 code VARCHAR(50) NOT NULL,
 name VARCHAR(150) NOT NULL,
 ip_address VARCHAR(45) NULL,
 description TEXT NULL,
 PRIMARY KEY(id),
 UNIQUE KEY cctv_reference_code(store_id,kind,code),
 UNIQUE KEY cctv_reference_identity(store_id,kind,id),
 CONSTRAINT cctv_reference_store FOREIGN KEY(store_id) REFERENCES stores(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE cctv_camera_details (
 camera_id BIGINT UNSIGNED NOT NULL,
 store_id BIGINT UNSIGNED NOT NULL,
 floor_kind ENUM('floors','camera-types','servers','security-levels') NOT NULL DEFAULT 'floors',
 type_kind ENUM('floors','camera-types','servers','security-levels') NOT NULL DEFAULT 'camera-types',
 server_kind ENUM('floors','camera-types','servers','security-levels') NOT NULL DEFAULT 'servers',
 security_kind ENUM('floors','camera-types','servers','security-levels') NOT NULL DEFAULT 'security-levels',
 floor_id BIGINT UNSIGNED NULL,
 type_id BIGINT UNSIGNED NULL,
 server_id BIGINT UNSIGNED NULL,
 security_id BIGINT UNSIGNED NULL,
 ip_address VARCHAR(45) NULL,
 channel SMALLINT UNSIGNED NULL,
 direction ENUM('UTARA','TIMUR_LAUT','TIMUR','TENGGARA','SELATAN','BARAT_DAYA','BARAT','BARAT_LAUT') NULL,
 location VARCHAR(255) NOT NULL DEFAULT '',
 new_name VARCHAR(150) NOT NULL DEFAULT '',
 brand_model VARCHAR(150) NOT NULL DEFAULT '',
 operation_mode ENUM('24H','BUSINESS_HOURS','CUSTOM') NOT NULL DEFAULT '24H',
 schedule_notes VARCHAR(500) NOT NULL DEFAULT '',
 actual_status ENUM('UNKNOWN','ONLINE','OFFLINE','ISSUE','INACTIVE') NOT NULL DEFAULT 'UNKNOWN',
 notes TEXT NULL,
 updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
 PRIMARY KEY(camera_id),
 UNIQUE KEY cctv_camera_ip(store_id,ip_address),
 UNIQUE KEY cctv_server_channel(store_id,server_id,channel),
 CONSTRAINT cctv_details_reference_kinds CHECK (floor_kind='floors' AND type_kind='camera-types' AND server_kind='servers' AND security_kind='security-levels'),
 CONSTRAINT cctv_details_camera FOREIGN KEY(store_id,camera_id) REFERENCES master_kamera(store_id,id) ON DELETE CASCADE ON UPDATE RESTRICT,
 CONSTRAINT cctv_details_floor FOREIGN KEY(store_id,floor_kind,floor_id) REFERENCES cctv_references(store_id,kind,id) ON DELETE RESTRICT,
 CONSTRAINT cctv_details_type FOREIGN KEY(store_id,type_kind,type_id) REFERENCES cctv_references(store_id,kind,id) ON DELETE RESTRICT,
 CONSTRAINT cctv_details_server FOREIGN KEY(store_id,server_kind,server_id) REFERENCES cctv_references(store_id,kind,id) ON DELETE RESTRICT,
 CONSTRAINT cctv_details_security FOREIGN KEY(store_id,security_kind,security_id) REFERENCES cctv_references(store_id,kind,id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
