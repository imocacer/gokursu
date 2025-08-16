package conditionals

//conditional şart,koşul demek

import "fmt"

func Demo1() {
	var hesap float64 = 1000
	var cekilmekIstenen float64 = 900

	if cekilmekIstenen > hesap {
		fmt.Println("Hesaptaki para yetersiz")
	}

	if cekilmekIstenen <= hesap {
		// <= küçük eşittir demek
		fmt.Println("Paranız hazırlanıyor")
		hesap = hesap - cekilmekIstenen
	}
	fmt.Printf("BİTTİ. Hesaptaki para : %v\n", hesap)
	// v value(değer) demek
	fmt.Println("BİTTİ. Hesaptaki para : " + fmt.Sprintf("%v", hesap))
	//Sprintf spring ifadeyi float a çevirerek formatlı yazmamızı sağlar
	//gerçek projelerde alttaki sprintf kullanılır
}
