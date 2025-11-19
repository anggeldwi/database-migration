package mapping

import (
	"migration-project/models"

	"github.com/google/uuid"
)

func MapEMRToSIMRS(old models.EMRPatient) models.SIMRSPatient {

	fullName := old.NamaDepan + " " + old.NamaBelakang

	return models.SIMRSPatient{
		PasienUUID:           uuid.New().String(),
		NamaLengkap:          fullName,
		TanggalLahir:         old.TanggalLahir,
		Gender:               old.JenisKelamin,
		Email:                old.Email,
		Telepon:              old.NoTelepon,
		AlamatLengkap:        old.Alamat,
		Kota:                 old.Kota,
		Provinsi:             old.Provinsi,
		KodePos:              old.KodePos,
		GolonganDarah:        old.GolonganDarah,
		NamaKontakDarurat:    old.KontakDarurat,
		TeleponKontakDarurat: old.NoKontakDarurat,
		TanggalRegistrasi:    old.TanggalRegistrasi,
	}
}
