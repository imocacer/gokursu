package loops

import "fmt"

func Demo3() {
	aklimdakiSayi := 80
	tahminEdilenSayi := 0
	fmt.Println("Bir sayı tahmin ediniz")
	fmt.Scanln(&tahminEdilenSayi) //kullanıcıdan okunan sayıyı "&" operatörüyle ister

	for aklimdakiSayi != tahminEdilenSayi {
		if tahminEdilenSayi > aklimdakiSayi {
			fmt.Println("Daha küçük bir sayı tahmin et") //kullanıcıya mesaj verme şekli
			fmt.Scanln(&tahminEdilenSayi)                //kullanıcıdan bilg alma şekli
		}

		if tahminEdilenSayi < aklimdakiSayi {
			fmt.Println("Daha büyük bir sayı tahmin et")
			fmt.Scanln(&tahminEdilenSayi)
		}
	}

	fmt.Println("Doğru tahmin")

}
