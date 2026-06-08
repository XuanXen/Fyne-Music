package main

func SequentialCari(judul string) int {
	for i := 0; i < jumlahData; i++ {
		if daftarMusik[i].Judul == judul {
			return i
		}
	}
	return -1
}

func BinaryCari(target string) int {

	left := 0
	right := jumlahData - 1

	for left <= right {
		mid := (left + right) / 2
		if daftarMusik[mid].Artis == target {
			return mid
		} else if daftarMusik[mid].Artis < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return -1
}
