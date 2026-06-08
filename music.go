package main

const MAX = 100

type Musik struct {
	Judul    string
	Artis    string
	Genre    string
	Rating   float64
	FilePath string
}

var daftarMusik [MAX]Musik
var jumlahData int
