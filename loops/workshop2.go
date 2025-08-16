package loops

import "fmt"

func Demo4() {
	aklimdakiSayi := 80
	tahminEdilenSayi := 0

	fmt.Println("Bir sayı tahmin et")
	fmt.Scanln(&tahminEdilenSayi)

	for aklimdakiSayi != tahminEdilenSayi {

		if tahminEdilenSayi > aklimdakiSayi {
			fmt.Println("Daha küçük bir sayı gir")
			fmt.Scanln(&tahminEdilenSayi)

		} else if tahminEdilenSayi < aklimdakiSayi {
			fmt.Println("Daha büyük bir sayı gir")
			fmt.Scanln(&tahminEdilenSayi)

		}
	}

	fmt.Println("bravo")

}
