package main

import (
	"encoding/json"
	"os"
)

func tambahMusik(

	judul string,
	artis string,
	genre string,
	rating float64,
) {
	if jumlahData < MAX {
		daftarMusik[jumlahData] = Musik{
			Judul:  judul,
			Artis:  artis,
			Genre:  genre,
			Rating: rating,
		}
		jumlahData++

		println("data Musik")

		for i := 0; i < jumlahData; i++ {
			println("Judul : ", daftarMusik[i].Judul)
			println("Artis :", daftarMusik[i].Artis)
			println("Genre :", daftarMusik[i].Genre)
			println("Rating :", daftarMusik[i].Rating)
			println("-------------")
		}
	}
}

func hapusMusik(index int) {
	for i := index; i < jumlahData-1; i++ {
		daftarMusik[i] = daftarMusik[i+1]
	}
	jumlahData--
}

func CariTopArtist() string {
	if jumlahData == 0 {
		return "No Artist" //2zxchuhuz
	}

	TopArtist := daftarMusik[0].Artis
	maxCount := 0

	for i := 0; i < jumlahData; i++ {
		count := 0

		for j := 0; j < jumlahData; j++ {
			if daftarMusik[i].Artis == daftarMusik[j].Artis {
				count++
			}
		}

		if count > maxCount {
			maxCount = count
			TopArtist = daftarMusik[i].Artis
		}
	}

	return TopArtist

}

func CariTrendingSong() string {

	if jumlahData == 0 {
		return "No Song"
	}

	topSong := daftarMusik[0].Judul
	ratingTertinggi := daftarMusik[0].Rating

	for i := 0; i < jumlahData; i++ {
		if daftarMusik[i].Rating > ratingTertinggi {
			ratingTertinggi = daftarMusik[i].Rating
			topSong = daftarMusik[i].Judul
		}
	}
	return "🎵 " + topSong
}

func savetoJSON() {
	file, err := os.Create("music.json")

	if err != nil {
		return
	}

	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent(
		"",
		"   ",
	)
	encoder.Encode(
		daftarMusik[:jumlahData],
	)
}

func loadFromJSON() {
	file, err := os.Open("music.json")

	if err != nil {
		return
	}

	defer file.Close()

	var data []Musik

	decoder := json.NewDecoder(file)

	err = decoder.Decode(&data)

	if err != nil {
		return
	}

	jumlahData = len(data)

	for i := 0; i < jumlahData; i++ {
		daftarMusik[i] = data[i]
	}
}
