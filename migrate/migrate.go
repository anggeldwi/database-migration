package migrate

import (
	"database/sql"
	"fmt"
	"log"
	"migration-project/mapping"
	"migration-project/models"
	"strings"
	"time"
)

const batchSize = 4000

func MigratePatients(src *sql.DB, dst *sql.DB) error {
	startMigration := time.Now()
	log.Println("Memulai proses migrasi pasien...")

	// Pastikan tabel tujuan ada di SIMRS
	_, err := dst.Exec(`
	CREATE TABLE IF NOT EXISTS pasien (
		pasien_uuid UUID PRIMARY KEY,
		nama_lengkap TEXT,
		tanggal_lahir DATE,
		gender TEXT,
		email TEXT,
		telepon TEXT,
		alamat_lengkap TEXT,
		kota TEXT,
		provinsi TEXT,
		kode_pos TEXT,
		golongan_darah TEXT,
		nama_kontak_darurat TEXT,
		telepon_kontak_darurat TEXT,
		tanggal_registrasi TIMESTAMP
	);
	`)
	if err != nil {
		return err
	}

	var lastID int
	for {
		batchStart := time.Now()

		rows, err := src.Query(`
			SELECT id_pasien, nama_depan, nama_belakang, tanggal_lahir,
			       jenis_kelamin, email, no_telepon, alamat, kota,
			       provinsi, kode_pos, golongan_darah, kontak_darurat,
			       no_kontak_darurat, tanggal_registrasi
			FROM pasien
			WHERE id_pasien > $1
			ORDER BY id_pasien
			LIMIT $2
		`, lastID, batchSize)

		if err != nil {
			return err
		}

		var batchData []models.SIMRSPatient
		count := 0
		for rows.Next() {
			var p models.EMRPatient
			err := rows.Scan(
				&p.IdPasien,
				&p.NamaDepan,
				&p.NamaBelakang,
				&p.TanggalLahir,
				&p.JenisKelamin,
				&p.Email,
				&p.NoTelepon,
				&p.Alamat,
				&p.Kota,
				&p.Provinsi,
				&p.KodePos,
				&p.GolonganDarah,
				&p.KontakDarurat,
				&p.NoKontakDarurat,
				&p.TanggalRegistrasi,
			)
			if err != nil {
				return err
			}

			newData := mapping.MapEMRToSIMRS(p)
			batchData = append(batchData, newData)
			lastID = p.IdPasien
			count++
		}
		rows.Close()

		if count == 0 {
			totalTime := time.Since(startMigration)
			log.Printf("Migrasi selesai! Total waktu: %s\n", totalTime)
			return nil
		}

		// Build batch insert query
		valueStrings := make([]string, 0, count)
		valueArgs := make([]interface{}, 0, count*14)
		for i, p := range batchData {
			idx := i * 14
			valueStrings = append(valueStrings, fmt.Sprintf(
				"($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)",
				idx+1, idx+2, idx+3, idx+4, idx+5, idx+6, idx+7, idx+8,
				idx+9, idx+10, idx+11, idx+12, idx+13, idx+14,
			))
			valueArgs = append(valueArgs,
				p.PasienUUID,
				p.NamaLengkap,
				p.TanggalLahir,
				p.Gender,
				p.Email,
				p.Telepon,
				p.AlamatLengkap,
				p.Kota,
				p.Provinsi,
				p.KodePos,
				p.GolonganDarah,
				p.NamaKontakDarurat,
				p.TeleponKontakDarurat,
				p.TanggalRegistrasi,
			)
		}

		insertSQL := fmt.Sprintf(`
			INSERT INTO pasien
			(pasien_uuid, nama_lengkap, tanggal_lahir, gender,
			 email, telepon, alamat_lengkap, kota, provinsi,
			 kode_pos, golongan_darah, nama_kontak_darurat,
			 telepon_kontak_darurat, tanggal_registrasi)
			VALUES %s
		`, strings.Join(valueStrings, ","))

		tx, err := dst.Begin()
		if err != nil {
			return err
		}

		_, err = tx.Exec(insertSQL, valueArgs...)
		if err != nil {
			tx.Rollback()
			return err
		}

		err = tx.Commit()
		if err != nil {
			return err
		}

		batchDuration := time.Since(batchStart)
		log.Printf("Batch selesai: %d rows | Waktu batch: %s | LastID: %d\n",
			count, batchDuration, lastID)
	}
}
