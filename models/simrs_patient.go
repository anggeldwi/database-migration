package models

import "time"

type SIMRSPatient struct {
	PasienUUID           string
	NamaLengkap          string
	TanggalLahir         time.Time
	Gender               string
	Email                string
	Telepon              string
	AlamatLengkap        string
	Kota                 string
	Provinsi             string
	KodePos              string
	GolonganDarah        string
	NamaKontakDarurat    string
	TeleponKontakDarurat string
	TanggalRegistrasi    time.Time
}
