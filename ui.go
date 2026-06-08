package main

import (
	"fmt"
	"strconv" //convert angka ke string buat real time update total songs

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	//Buat musiknya guys
	"os"

	"github.com/faiface/beep"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/speaker"
)

var currentStreamer beep.StreamSeekCloser
var currentCtrl *beep.Ctrl

func PlayMusic(
	filePath string,
) {

	if currentStreamer != nil {

		currentStreamer.Close()
	}

	f, err := os.Open(filePath)

	if err != nil {
		return
	}

	streamer,
		_,
		err := mp3.Decode(f)

	if err != nil {

		println(err.Error())

		return
	}

	currentStreamer = streamer

	currentCtrl = &beep.Ctrl{

		Streamer: streamer,

		Paused: false,
	}

	speaker.Play(currentCtrl)
}

func PauseMusic() {
	if currentCtrl != nil {
		currentCtrl.Paused = !currentCtrl.Paused
	}
}

func StopMusic() {
	if currentStreamer != nil {
		speaker.Clear()
		currentStreamer.Close()
	}
}

func makeUI(window fyne.Window) fyne.CanvasObject {

	// ====== Input Music
	judulEntry := widget.NewEntry()
	judulEntry.SetPlaceHolder("Masukin Judulnya")

	artisEntry := widget.NewEntry()
	artisEntry.SetPlaceHolder("Masukin Nama Artis")

	genreEntry := widget.NewEntry()
	genreEntry.SetPlaceHolder("Masukin Genrenya")

	ratingEntry := widget.NewEntry()
	ratingEntry.SetPlaceHolder("Masukin Rating")

	//Bagian Realtime Label Dul, semuanya dinamis

	//Interaktif Library
	totalSongsLabel := widget.NewLabel("0 Songs")

	// interaktif top artist
	topArtistLabel := widget.NewLabel("No Artist")

	//Interaktif Trending song by rating
	trendingSongLabel := widget.NewLabel("No Trending Song")

	//Sampe ini realtime labelnya dul

	// Tempat penyimpanan card lagu di UI ini, dan disusun vertikal karena VBox
	musicList := container.NewVBox()

	//Variabel Edit Lagu cong, kalo -1 berarti add lagu doang, kalo 2 tandanya lagi edit index ke 2
	editIndex := -1

	//Ambil Load data dari JSOn
	loadFromJSON()

	// Template reusable dul biar gak buat card berkali-kali
	// Di dalem sini ada Edit, kalo di klik dia akan otomatis keisi data lama dan tinggal resubmit
	// Ada Remove juga, dia hapus array, hapus Card di UI dan update Dashboardnya
	CreateMusicCard := func(index int) *widget.Card {

		var musicCard *widget.Card // Ini isinya Visual Card lagu, ada judul artis dll

		playButton := widget.NewButton(
			"▶ Play",
			func() {
				go PlayMusic(
					daftarMusik[index].FilePath,
				)
			},
		)

		pauseButton := widget.NewButton(

			"⏸ Pause",

			func() {

				PauseMusic()
			},
		)

		stopButton := widget.NewButton(

			"⏹ Stop",

			func() {

				StopMusic()
			},
		)

		playButton.Alignment = widget.ButtonAlignCenter

		editButton := widget.NewButton("✏️ Edit", func() {

			judulEntry.SetText(
				daftarMusik[index].Judul,
			)

			artisEntry.SetText(
				daftarMusik[index].Artis,
			)

			genreEntry.SetText(
				daftarMusik[index].Genre,
			)

			ratingEntry.SetText(
				fmt.Sprintf(
					"%.1f",
					daftarMusik[index].Rating,
				),
			)

			editIndex = index
		})

		//Biar cemter Editnya
		editButton.Alignment = widget.ButtonAlignCenter

		deleteButton := widget.NewButton("🗑️ Delete", func() {

			hapusMusik(index)
			savetoJSON()
			totalSongsLabel.SetText(
				strconv.Itoa(jumlahData) + " Songs",
			)

			topArtistLabel.SetText(
				CariTopArtist(),
			)

			trendingSongLabel.SetText(
				CariTrendingSong(),
			)

			musicList.Remove(musicCard)
		})

		//Biar center
		deleteButton.Alignment = widget.ButtonAlignCenter

		musicCard = widget.NewCard(

			"",
			"",

			container.NewVBox(
				widget.NewLabelWithStyle(
					daftarMusik[index].Judul,
					fyne.TextAlignLeading,
					fyne.TextStyle{
						Bold: true,
					},
				),

				widget.NewLabel(
					daftarMusik[index].Artis,
				),

				widget.NewSeparator(),

				widget.NewLabel(
					daftarMusik[index].Genre+
						" • ⭐"+fmt.Sprintf(
						"%.1f",
						daftarMusik[index].Rating,
					),
				),
				container.NewHBox(
					playButton,
					pauseButton,
					stopButton,
					editButton,
					deleteButton,
				),
			),
		)

		return musicCard
	}

	//refresh ui ketika sorting, dengan array sebagai sumber data utama dul
	RefreshLibraryUI := func() {
		musicList.RemoveAll() // bangun ulang Ui dari array

		for i := 0; i < jumlahData; i++ {
			musicList.Add(
				CreateMusicCard(i),
			)
		}
	}

	//Buat Refresh hasil JSOn
	RefreshLibraryUI()

	// Ini isinya  : Tambah lagu, Edit lagu, Validasi Input, Update dashboard
	addButton := widget.NewButton("Tambahkan Music", func() {

		//validasi Input User
		if judulEntry.Text == "" {
			dialog.ShowInformation(
				"Error",
				"Judul lagu tidak boleh kosong",
				window,
			)
			return
		}

		if artisEntry.Text == "" {
			dialog.ShowInformation(
				"Error",
				"Nama Artist tidak boleh kosong",
				window,
			)
			return
		}

		if genreEntry.Text == "" {
			dialog.ShowInformation(
				"Error",
				"Genre tidak boleh kosong",
				window,
			)
			return
		}

		//buat rating error handling

		rating, err := strconv.ParseFloat(ratingEntry.Text, 64)
		if err != nil {
			dialog.ShowInformation(
				"Error",
				"Rating harus berupa angka",
				window,
			)
			return
		}

		//rating skala 1-6
		if rating < 1 || rating > 5 {
			dialog.ShowInformation(
				"Error",
				"Rating harus antara 1 sampai 5",
				window,
			)
			return
		}

		//kalo true berarti tambah lagu baru, kalo false ubah data lama
		if editIndex == -1 {

			tambahMusik(
				judulEntry.Text,
				artisEntry.Text,
				genreEntry.Text,
				rating,
			)

			savetoJSON()

		} else {

			daftarMusik[editIndex].Judul = judulEntry.Text
			daftarMusik[editIndex].Artis = artisEntry.Text
			daftarMusik[editIndex].Genre = genreEntry.Text
			daftarMusik[editIndex].Rating = rating

			editIndex = -1
			savetoJSON()
		}

		RefreshLibraryUI()

		//Ini Dasboard realtime kita dul, ada 3
		//Total lagu
		totalSongsLabel.SetText(
			strconv.Itoa(jumlahData) + " Songs",
		)

		//Topartist
		topArtistLabel.SetText(
			CariTopArtist(),
		)
		//Tranding song based on rating
		trendingSongLabel.SetText(
			CariTrendingSong(),
		)
		// Sampe sini aja dul

		//Ini ngosongin form setelah input
		judulEntry.SetText("")
		artisEntry.SetText("")
		genreEntry.SetText("")
		ratingEntry.SetText("")

	})

	//Buat fitur upload mp3

	importMusicButton := widget.NewButton(

		"📂 Import MP3",

		func() {

			fileDialog := dialog.NewFileOpen(

				func(
					reader fyne.URIReadCloser,
					err error,
				) {

					if err != nil {
						return
					}

					if reader == nil {
						return
					}

					filePath :=
						reader.URI().Path()

					fileName :=
						reader.URI().Name()

					tambahMusik(

						fileName,

						"Unknown Artist",

						"Unknown Genre",

						0,
					)

					daftarMusik[jumlahData-1].
						FilePath = filePath

					savetoJSON()

					RefreshLibraryUI()
				},

				window,
			)

			fileDialog.SetFilter(

				storage.NewExtensionFileFilter(
					[]string{".mp3"},
				),
			)

			fileDialog.Show()
		},
	)

	// Buat Search
	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder(("Cari Judul Lagu"))

	// Sequential Search ada disini dul. funcnya di search.go
	searchResult := widget.NewLabel("")
	searchButton := widget.NewButton("Search", func() {
		index := SequentialCari(searchEntry.Text)
		if index != -1 {
			searchResult.SetText(
				"Judul Ditemukan: " + daftarMusik[index].Judul + " " + daftarMusik[index].Artis,
			)
		} else {
			searchResult.SetText("Lagu Tidak Ditemukan")
		}
	})

	// Interaktif Tambah Music
	addMusicSection := widget.NewCard(
		"Tambahkan Music baru Manual/Upload File .mp3",
		"Masukan lagu favorite kamu",

		container.NewVBox(
			judulEntry,
			artisEntry,
			genreEntry,
			ratingEntry,
			addButton,
			importMusicButton,
		),
	)

	//Interaktir Library
	librarySection := container.NewVBox(
		widget.NewRichTextFromMarkdown("## 🎵 Music Library"),
		musicList,
	)

	//binary search dan Searching disini dul, dia data musicnya harus di Sorting dulu abis tu refresh UI baru deh dia binary search
	binaryButton := widget.NewButton("Binary Search", func() {

		SelectionSortAsc()
		RefreshLibraryUI()

		index := BinaryCari(searchEntry.Text)
		if index != -1 {
			searchResult.SetText(
				"Artis ditemukan: " +
					daftarMusik[index].Artis + " " + daftarMusik[index].Judul,
			)

		} else {
			searchResult.SetText(
				"Artis tidak ditemukan",
			)
		}
	})

	realMusicButton := widget.NewButton(
		"Search Via Online ",
		func() {
			judul, artis, genre, cover :=
				cariMusik(
					searchEntry.Text,
				)
			_ = cover
			if judul == "" {
				dialog.ShowInformation(
					"Not Found",
					"Lagu Ga ketemu",
					window,
				)
				return
			}
			judulEntry.SetText(judul)
			artisEntry.SetText(artis)
			genreEntry.SetText(genre)
		},
	)

	sortButton := widget.NewButton("Selection Sort A-Z", func() {

		SelectionSortAsc()
		RefreshLibraryUI()

		for i := 0; i < jumlahData; i++ {

			println(daftarMusik[i].Artis)

		}
	})

	sortDescButton := widget.NewButton(
		"Selection Sort Z-A",
		func() {
			SelectionSortDesc()
			RefreshLibraryUI()
		},
	)

	insertionAscButton := widget.NewButton(

		"Insertion Sort A-Z",

		func() {

			InsertionSortAsc()

			RefreshLibraryUI()
		},
	)

	insertionDescButton := widget.NewButton(

		"Insertion Sort Z-A",

		func() {

			InsertionSortDesc()

			RefreshLibraryUI()
		},
	)

	// Interaktif Search, dan bagian UI Search semua disini
	searchSection := widget.NewCard(
		"Search Music",
		"Search Jika Ingin Menggunakan Search By Judul, Binary Untuk Search by Artist, Kamu juga bisa menggunakan Online Search untuk auto fill formnya :)",

		container.NewVBox(
			searchEntry,

			container.NewHBox(
				searchButton,

				binaryButton,

				realMusicButton,
			),
			searchResult,
		),
	)

	// Sorting disini dul
	sortSection := widget.NewCard(
		"Sort Music",
		"Urutkan lagu berdasarkan artis",

		container.NewVBox(
			container.NewHBox(
				sortButton,
				sortDescButton,
			),

			container.NewHBox(
				insertionAscButton,
				insertionDescButton,
			),
		),
	)

	dashboardSection := container.NewAdaptiveGrid(
		3,

		widget.NewCard(
			"🎵 Total Songs",
			"Your music collection",
			totalSongsLabel,
		),

		widget.NewCard(
			"🎤 Top Artist",
			"Most played artist",
			topArtistLabel,
		),

		widget.NewCard(
			"🔥 Trending Song",
			"Highest rated song",
			trendingSongLabel,
		),
	)

	// ===== CONTENT ===== alias UI utama aplikasi kita dul
	content := container.NewVBox(
		widget.NewRichTextFromMarkdown("# Welcome Back Mau Dengerin Apaaa:) "),

		//Ambil dari variabel diluar content
		dashboardSection,
		addMusicSection,
		librarySection,
		searchSection,
		sortSection,
	)

	//Navbar Interaktif, biar bisa di scroll
	scrollContent := container.NewVScroll(
		container.NewPadded(content),
	)

	//Navbar biar enak di styling
	homeButton := widget.NewButton(
		"🏠 Home",
		func() {

			scrollContent.Offset.Y = 0
			scrollContent.Refresh()
		},
	)

	addMusicButton := widget.NewButton(
		"➕ Add Music",
		func() {

			scrollContent.Offset.Y = 250
			scrollContent.Refresh()
		},
	)

	libraryButton := widget.NewButton(
		"🎼 Library",
		func() {

			scrollContent.Offset.Y = 500
			scrollContent.Refresh()
		},
	)

	searchNavButton := widget.NewButton(
		"🔍 Search",
		func() {

			scrollContent.Offset.Y = 900
			scrollContent.Refresh()
		},
	)

	sortNavButton := widget.NewButton(
		"📊 Sort",
		func() {

			scrollContent.Offset.Y = 1100
			scrollContent.Refresh()
		},
	)

	// ===== NAVBAR ===== alias 5 logo dikiri atas dul
	sidebar := container.NewVBox(
		widget.NewRichTextFromMarkdown(
			"# 🎵 Fyne Music",
		),
		widget.NewLabel(
			"Music Manager",
		),

		widget.NewSeparator(),

		homeButton,
		addMusicButton,
		libraryButton,
		searchNavButton,
		sortNavButton,
	)

	// ===== MAIN LAYOUT =====
	mainLayout := container.NewBorder(
		nil,
		nil,
		sidebar,
		nil,
		scrollContent,
	)

	return mainLayout
}
