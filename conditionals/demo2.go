package conditionals

import "fmt"

func Demo2() {
	var hesap float64 = 1000
	var cekilmekIstenen float64 = 1000

	if cekilmekIstenen > hesap {
		fmt.Println("Hesaptaki para yetersiz")
	} else if cekilmekIstenen == hesap {
		fmt.Println("Paranız hazırlanyor")
		fmt.Println("Dikkat,hesapta para kalmadı")
		/*sadece else if ve if varsa ikiside çalışmayabilir çünkü else
		if ama demek yani yani sadece biri çalışır ya da ikiside çalışmaz.*/
	} else {
		fmt.Println("Paranız hazırlanyor")
		// if ve else şart blogundan yalnızca biri çalışır.
		// bu 3 şart bloguda da varsa mutlaka biri çalışacaktır
	}

}
