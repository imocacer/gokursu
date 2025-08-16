package variables

//module>package>function

import "fmt"

//import paket dahil etmek demek

func Demo1() {
	/*okunurluğu arttırmak için
	camelCase veya PascalCase şeklinde fonk. ismi yazılır.
	go dilinde kelimelerin ilk harfleri büyük yazılan PascalCase kullanılır.
	*/

	var metin string = "Merhaba İmran!"
	//"" işareti sadece string te kullanılır
	fmt.Print(metin)
	fmt.Print("Merhaba Dünya!")
	fmt.Println("Merhaba Dünya!")
	fmt.Println("Merhaba Dünya!")
	//-ln eki kendisinden sonrakinde bir alt satıra geçirir
	/*var=değişken , metin=takma ad ,
	string=metinsel veri tipi*/
	//var = açık değişken tanımlama yöntemidir

	//integer tam sayı
	var kdv int = 10
	fmt.Println(kdv)
	fmt.Println(100 + (100 * 10 / 100))
	fmt.Println(100 + kdv)
	//int=integer dan geliyor tamsayı anlamına gelir

	var kdv2 float32 = 0.1
	fmt.Println(kdv2)
	fmt.Println(100 + 100*kdv2)

	//float hem tam sayı hemde ondalıklı sayılarda kullanılır

	kdv3 := 25.2
	//başka bir değişken tanımlama yöntemi
	// : atama demek yani kdv3 önceden vardıda ona atama yapmışız gibi
	//:= hem tanımlıyorum hem atama yapıyorum demek
	fmt.Println(kdv3)
	fmt.Printf("veri tipi : %T\n", kdv3)
	//T type ifade eder
	//printf formatlı yazdırma f formattan geliyo
	//veri tipindeki %T nin yanındaki -\n bir altsatıra geçmesini sağlar.

	var durum bool
	//mantıksal veri tipi
	var metin1 string = "engin"
	var metin2 string = "engin"

	durum = metin1 != metin2
	//= değer atamak , == eşit mi demek , != farklı mı sorusunu sorar

	fmt.Println(durum)
	fmt.Println(!durum) /*bool değişkeninin önüne ! koyabilirsiniz string,floatın veya
	int'in önüne koyulmaz*/
	/*durumun önüne ! koyarsak mantıksal değerin
	tersini yazar sonuç true ise false yazmak gibi*/
}
