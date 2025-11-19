package models

import (
	"time"
)

type EMRPatient struct {
	IdPasien          int
	NamaDepan         string
	NamaBelakang      string
	TanggalLahir      time.Time
	JenisKelamin      string
	Email             string
	NoTelepon         string
	Alamat            string
	Kota              string
	Provinsi          string
	KodePos           string
	GolonganDarah     string
	KontakDarurat     string
	NoKontakDarurat   string
	TanggalRegistrasi time.Time
}
