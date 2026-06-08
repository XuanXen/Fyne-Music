package main

func SelectionSortAsc() {
	for i := 0; i < jumlahData; i++ {
		minIndex := i
		for j := i; j < jumlahData; j++ {
			if daftarMusik[j].Artis < daftarMusik[minIndex].Artis {
				minIndex = j
			}
		}
		daftarMusik[i], daftarMusik[minIndex] = daftarMusik[minIndex], daftarMusik[i]
	}
}

func SelectionSortDesc() {

	for i := 0; i < jumlahData; i++ {

		maxIndex := i

		for j := i; j < jumlahData; j++ {

			if daftarMusik[j].Artis >
				daftarMusik[maxIndex].Artis {

				maxIndex = j
			}
		}

		daftarMusik[i],
			daftarMusik[maxIndex] =

			daftarMusik[maxIndex],
			daftarMusik[i]
	}
}

func InsertionSortAsc() {

	for i := 1; i < jumlahData; i++ {

		key := daftarMusik[i]

		j := i - 1

		for j >= 0 &&
			daftarMusik[j].Artis > key.Artis {

			daftarMusik[j+1] =
				daftarMusik[j]

			j--
		}

		daftarMusik[j+1] = key
	}
}

func InsertionSortDesc() {

	for i := 1; i < jumlahData; i++ {

		key := daftarMusik[i]

		j := i - 1

		for j >= 0 &&
			daftarMusik[j].Artis < key.Artis {

			daftarMusik[j+1] =
				daftarMusik[j]

			j--
		}

		daftarMusik[j+1] = key
	}
}
