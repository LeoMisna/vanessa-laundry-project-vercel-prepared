package repository

import "errors"

var ErrNotFound = errors.New("data tidak ditemukan")
var ErrInvalidOrder = errors.New("order tidak valid")
var ErrInactiveService = errors.New("layanan tidak aktif")
var ErrInvalidTransition = errors.New("transisi status tidak valid")
var ErrOrderNumberExhausted = errors.New("nomor order harian habis")
var ErrPaymentExceedsBalance = errors.New("jumlah pembayaran melebihi sisa tagihan")
