package loops

import "fmt"

func Demo1() {

	var metin string = "Merhaba Dünya!"
	i := 1
	//indexten gelir döngülerde kullanılır,türkçesi sayaç demek
	//başlangıç değerini ve o döngünün sonraki eleman sayısını tutmaya yarar
	for i <= 5 { //if döngüsü gibi bu blok sağlanıyorsa alttaki yazdırılır.
		fmt.Println(metin)
		//infinite loop(sonsuz döngü) bu halde sonsuz döngüye girer
		i = i + 1 //bu döngüyü bitirir

	}
	fmt.Println("Bitti")

}
