package main

import (
	"errors"
	"fmt"
)

const jenisKelaminLaki, jenisKelaminPerempuan = "Laki-laki", "Perempuan"

func main() {
	// var name string = "abdul"
	// var kata = "hello world"
	// const makan string = "Makan"

	// fmt.Println("hello world")
	// fmt.Println(`hellow world dada`)
	// fmt.Println(name)
	// fmt.Println("hello", true)
	// fmt.Printf("hello %s\n", "abdul")
	// fmt.Println(kata)
	// kata = "hamzan"
	// fmt.Println(kata)
	// fmt.Println(makan)

	fmt.Println(jenisKelaminLaki, jenisKelaminPerempuan)

	var pointerSaya *string

	var kalimat = "pointer saya"
	pointerSaya = &kalimat

	fmt.Println(pointerSaya)  // alamat
	fmt.Println(*pointerSaya) // value

	// var data = "hello abdul"
	// var pointerData *string = &data
	// *pointerData = "data updare"
	// fmt.Println(*pointerData)
	// fmt.Println(data)
	// var password = true
	// var username = true
	// fmt.Println(!password)
	// fmt.Println(password || username)
	// fmt.Println(password && username)
	// sayHello()

	// cetakAngka(34)

	// var resultJumlah = jumlah(10, 20)
	// fmt.Println(resultJumlah)

	// hasilKali, hasilBagi := kaliBagi(20, 2)
	// fmt.Printf("hasil kali %d\n", hasilKali)
	// fmt.Printf("hasil bagi %d\n", hasilBagi)

	// cetakSemua("abdul", "hamzan", "adaf")
	// var result = total(1, 2, 3, 4)

	// fmt.Println(result)

	// cetakSaja()

	// func() {

	// 	fmt.Println("involke function")

	// }()

	// operationAngka(2, kuadrat)
	// operationAngka(2, kubik)
	// conditional()

	// hasil, err := hasilBagi(20, 0)
	// if err != nil {
	// 	fmt.Println(err.Error())
	// } else {
	// 	fmt.Println(hasil)

	// }

	// defer func() {
	// 	r := recover()

	// 	fmt.Println("menangkap error panic ", r)

	// }()

	// var hasil = hasilBagiPanic(10, 0)
	// fmt.Println(hasil)

	// tidak terekskusi
	// fmt.Println("program keluar")

	// perulangan()
	// iteration()

	// siceTipeData()

	// tipedataMap()

	// tipeDataStruct()
	tipeDataInterface()

}

func sayHello() {
	fmt.Println("hello")
}

func cetakAngka(angka int) {
	fmt.Printf("cetak angka - %d\n", angka)
}

func jumlah(val1 int, val2 int) int {
	return val1 + val2
}

func kaliBagi(val1 int, val2 int) (int, int) {

	return val1 * val2, val1 / val2

}

func cetakSemua(kata ...string) {
	fmt.Println(kata)
}

func total(x, y int, angka ...int) int {
	hasil := x + y
	for _, n := range angka {
		hasil += n

	}
	return hasil
}

var cetakSaja = func() {
	fmt.Println("cetak saha")
}

func operationAngka(angka int, fx func(int) int) {
	hasil := fx(angka)

	fmt.Println(hasil)
}

func kuadrat(angka int) int {
	return angka * angka
}
func kubik(angka int) int {
	return angka * angka * angka
}

func cekSaldo() int {
	return 10_000
}
func conditional() {

	var saldoMinimum = 5_000

	var x = 2
	var y = 5
	if x < y {
		fmt.Println("ya, x < y")
	}

	if saldoSekarang := cekSaldo(); saldoSekarang >= saldoMinimum {
		fmt.Println("Penarikan berhasil")
	} else {
		fmt.Println("Opps, saldo tidak mencukupi")
	}

	var warna = "merah"

	switch warna {
	case "merah":
		fmt.Println("ya merah")

	case "biru":
		fmt.Println("ya biru")

	default:
		fmt.Println("tidak masuk ke dalam switch case")

	}

}

func hasilBagi(x, y int) (int, error) {
	if y == 0 {
		return y, errors.New("Terjadi kesalahan tidak bisa membagi dengan nol")
	}

	return x / y, nil

}

func hasilBagiPanic(x, y int) int {
	if y == 0 {
		panic("Terjadi kesalahan tidak bisa membagi dengan nol")
	}

	return x / y
}

func perulangan() {
	var warna []string = []string{"merah", "kuning", "hijau"}
	var i int

	for i = 0; i < len(warna); i++ {
		fmt.Println(warna[i])

	}

	for _, el := range warna {
		fmt.Println("for-range:", el)
	}

	var hobbies = [3]string{1: "makan", 2: "membaca", 0: "coding"}

	for _, el := range hobbies {
		fmt.Println(el)
	}
}

func iteration() {

	var i int = 0

	for i != 10 {
		fmt.Println("iterasi ke-", i)
		i++
	}

}

func siceTipeData() {
	var warna []string = make([]string, 10)
	warna = []string{"merah", "kuning", "hijau"}
	warna = append(warna, "biru")
	var warni []string
	var tampung []string = []string{"orange", "ungu"}
	fmt.Println(warna)
	fmt.Println(len(warna))
	fmt.Println(cap(warna))
	warni = append(warna, tampung...)
	fmt.Println(warni)

	fmt.Println(warna[0:2])
	fmt.Println(warna[2:4])

}

func tipedataMap() {

	var hobbies map[string]string = map[string]string{"abdul": "baca", "desi": "dokter"}

	fmt.Println(hobbies)
	hobbies["sintya"] = "lab"

	for k, val := range hobbies {
		fmt.Printf("key=%v and value=%v\n", k, val)
	}

	fmt.Println(hobbies["abdul"])
}

type Geometri struct {
	luas     int
	keliling int
}
type BangunRuang struct {
	Geometri // embeded struct
	panjang  int
	lebar    int
}

// method di dalam struct
func (b BangunRuang) luas() int {
	return b.panjang * b.lebar
}

func (b *BangunRuang) aturPanjang(p int) {
	b.panjang = p
}

func tipeDataStruct() {

	// var persegi BangunRuang = BangunRuang{10, 10}
	var persegi BangunRuang = BangunRuang{panjang: 10, lebar: 10, Geometri: Geometri{luas: 0, keliling: 0}}

	// buat struct dalam pointer
	var persegi2 = &BangunRuang{panjang: 10, lebar: 10, Geometri: Geometri{0, 0}}

	fmt.Println("panjang:", persegi.panjang)
	fmt.Println("lebar:", persegi.lebar)
	persegi.aturPanjang(20)
	fmt.Println("luas:", persegi.luas())
	fmt.Println("panjang persegi2:", (*persegi2).panjang)

	var persegi3 = struct {
		panjang int
		lebar   int
	}{10, 10}

	fmt.Println(persegi3.panjang)

}

type BangunRuang2 interface {
	luas() float64
}
type Persegi struct {
	sisi float64
}

type Lingkaran struct {
	diameter float64
}
type Segitiga struct {
	tinggi float64
	alas   float64
}

func (p Persegi) luas() float64 {
	return p.sisi * p.sisi

}
func (l Lingkaran) luas() float64 {
	r := l.diameter / 2
	return 3.14 * r * r

}

func (s Segitiga) luas() float64 {
	return (s.alas * s.tinggi) / 2

}

func HasilLuas(br BangunRuang2) {
	fmt.Println("HASIL LUAS :", br.luas())
}

type BahanBakar = string

func tipeDataInterface() {
	var persegi = Persegi{sisi: 10.0}
	var segitiga = Segitiga{alas: 10.3, tinggi: 200.2}
	var linkaran = Lingkaran{diameter: 20.2}

	HasilLuas(persegi)
	HasilLuas(segitiga)
	HasilLuas(linkaran)

	// type alasia

	var mesin BahanBakar = "solar"
	var arko BahanBakar = "Air"

	fmt.Println(mesin)
	fmt.Println(arko)

	var arrayAny []any = []any{"adad", true, 22}
	fmt.Println(arrayAny)

}
