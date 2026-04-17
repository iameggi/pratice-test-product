package domerror

import "errors"

var (
	ErrUnauthorized                 = errors.New("tidak memiliki akses")
	ErrInvalidToken                 = errors.New("token tidak valid")
	ErrInvalidInput                 = errors.New("input tidak valid")
	ErrFailedToCreateAuthentication = errors.New("gagal membuat otentikasi")
	ErrInternalServer               = errors.New("terjadi kesalahan pada server")
	ErrEmailAlreadyExists           = errors.New("email sudah terdaftar")
	ErrEmailNotFound                = errors.New("email tidak ditemukan")
	ErrEmailOrPasswordIncorrect     = errors.New("email atau password salah")
	ErrUserNotFound                 = errors.New("pengguna tidak ditemukan")
)

var (
	ErrProductNotFound        = errors.New("data produk tidak ditemukan")
	ErrProductIdAlreadyExists = errors.New("ID produk sudah ada")
	ErrProductUpdateFailed    = errors.New("gagal mengupdate produk")
	ErrProductDeleteFailed    = errors.New("gagal menghapus produk")
)

var (
	ErrTypeProdukNotFound        = errors.New("data tipe produk tidak ditemukan")
	ErrTypeProdukIdAlreadyExists = errors.New("ID tipe produk sudah ada")
	ErrTypeProdukUpdateFailed    = errors.New("gagal mengupdate tipe produk")
	ErrTypeProdukDeleteFailed    = errors.New("gagal menghapus tipe produk")
)
