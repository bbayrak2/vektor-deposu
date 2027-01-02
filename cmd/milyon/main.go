// milyon: T5 ve M1 için 1.000.000 vektörlü tek düğüm deneyi.
//
// Kullanım (düğüm konteynerinde: docker compose exec --index 1 dugum ...):
//
//	milyon yukle -klasor /veri/milyon -n 1000000
//	    metin.dat ve vektor.dat dosyalarını DiskDepo biçiminde doğrudan yazar.
//	    (Kaydet ile 1.000.000 kayıt 2.000.000 fsync demektir; saatler sürerdi.
//	    Bu yüzden dosyalar tek seferde yazılıp en sonda bir kez fsync edilmektedir.)
//
//	milyon ara -klasor /veri/milyon -yontem mmap -tekrar 3           (T5, M1 sıcak)
//	milyon ara -klasor /veri/milyon -yontem read -tekrar 3           (M1 sıcak)
//	milyon ara -klasor /veri/milyon -yontem mmap -tekrar 3 -soguk    (M1 soğuk)
//	milyon ara -klasor /veri/milyon -yontem read -tekrar 3 -soguk    (M1 soğuk)
//
// Her aramada süre ve getrusage ile minor/major page fault sayıları yazdırılmaktadır.
package main

import (
	"encoding/binary" // LittleEndian
	"errors"          // Is
	"flag"            // FlagSet
	"fmt"             // Printf
	"hash/crc32"      // ChecksumIEEE
	"io"              // ReadFull, EOF
	"math"            // Float32bits, Float32frombits
	"math/rand"       // deterministik rastgele vektörler
	"os"              // Create, Open, Args, Exit
	"path/filepath"   // Join
	"syscall"         // Getrusage, Fdatasync, fadvise64
	"time"            // Now, Since

	"vektordeposu/dugum"
	"vektordeposu/vektor"
)

const vektorKayit = 8 + vektor.Bayt // 1544

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "kullanım: milyon yukle|ara [seçenekler]")
		os.Exit(2)
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	klasor := fs.String("klasor", "/veri/milyon", "veri klasörü")
	n := fs.Int("n", 1000000, "kayıt sayısı (yukle)")
	yontem := fs.String("yontem", "mmap", "mmap | read (ara)")
	tekrar := fs.Int("tekrar", 3, "ölçüm tekrarı (ara)")
	soguk := fs.Bool("soguk", false, "her aramadan önce vektor.dat'ı önbellekten at (ara)")
	fs.Parse(os.Args[2:])

	var err error
	switch os.Args[1] {
	case "yukle":
		err = yukle(*klasor, *n)
	case "ara":
		err = olc(*klasor, *yontem, *tekrar, *soguk)
	default:
		err = fmt.Errorf("bilinmeyen komut: %s", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "hata:", err)
		os.Exit(1)
	}
}

// yukle, n kaydı DiskDepo'nun dosya biçiminde yazmaktadır.
func yukle(klasor string, n int) error {
	if err := os.MkdirAll(klasor, 0o755); err != nil {
		return err
	}
	mf, err := os.Create(filepath.Join(klasor, "metin.dat"))
	if err != nil {
		return err
	}
	defer mf.Close()
	vf, err := os.Create(filepath.Join(klasor, "vektor.dat"))
	if err != nil {
		return err
	}
	defer vf.Close()

	r := rand.New(rand.NewSource(1)) // aynı tohum → her seferinde aynı vektörler
	vk := make([]byte, vektorKayit)
	basla := time.Now()
	for i := 1; i <= n; i++ {
		m := []byte(fmt.Sprintf("kayıt %d", i))
		mk := make([]byte, 16+len(m))
		binary.LittleEndian.PutUint64(mk[0:8], uint64(i))
		binary.LittleEndian.PutUint32(mk[8:12], uint32(len(m)))
		binary.LittleEndian.PutUint32(mk[12:16], crc32.ChecksumIEEE(m))
		copy(mk[16:], m)
		if _, err := mf.Write(mk); err != nil {
			return err
		}
		binary.LittleEndian.PutUint64(vk[0:8], uint64(i))
		for j := 0; j < vektor.Boyut; j++ {
			binary.LittleEndian.PutUint32(vk[8+4*j:], math.Float32bits(float32(r.NormFloat64())))
		}
		if _, err := vf.Write(vk); err != nil {
			return err
		}
	}
	if err := mf.Sync(); err != nil {
		return err
	}
	if err := vf.Sync(); err != nil {
		return err
	}
	fmt.Printf("%d kayıt yazıldı (%.1f MB vektör), %.1f sn\n",
		n, float64(n*vektorKayit)/1e6, time.Since(basla).Seconds())
	return nil
}

// olc, aramayı tekrar kez çalıştırıp süreyi ve page fault sayılarını yazdırmaktadır.
func olc(klasor, yontem string, tekrar int, soguk bool) error {
	yol := filepath.Join(klasor, "vektor.dat")
	sorgu := make([]float32, vektor.Boyut)
	r := rand.New(rand.NewSource(2))
	for j := range sorgu {
		sorgu[j] = float32(r.NormFloat64())
	}

	var d *dugum.DiskDepo
	ac := func() error {
		var err error
		d, err = dugum.AcDiskDepo(klasor)
		return err
	}
	if yontem == "mmap" {
		if err := ac(); err != nil {
			return err
		}
		defer func() { d.Kapat() }()
	}

	ara := func() ([]vektor.Sonuc, error) {
		if yontem == "read" {
			return araRead(yol, sorgu, 10)
		}
		return d.Ara(sorgu, 10)
	}

	// Sıcak ölçümde önce bir kez ısıt (dosya sayfa önbelleğine girsin)
	if !soguk {
		if _, err := ara(); err != nil {
			return err
		}
	}

	var toplam time.Duration
	for t := 1; t <= tekrar; t++ {
		if soguk {
			if yontem == "mmap" {
				d.Kapat() // eşlenmiş sayfalar önbellekten atılamaz: önce munmap
			}
			if err := onbellektenAt(yol); err != nil {
				return err
			}
			if yontem == "mmap" {
				if err := ac(); err != nil {
					return err
				}
			}
		}
		var once, sonra syscall.Rusage
		syscall.Getrusage(syscall.RUSAGE_SELF, &once)
		basla := time.Now()
		s, err := ara()
		sure := time.Since(basla)
		syscall.Getrusage(syscall.RUSAGE_SELF, &sonra)
		if err != nil {
			return err
		}
		toplam += sure
		fmt.Printf("%d. %-4s süre %7.1f ms   minor fault %7d   major fault %6d   en iyi id %d\n",
			t, yontem, float64(sure.Microseconds())/1000,
			sonra.Minflt-once.Minflt, sonra.Majflt-once.Majflt, s[0].ID)
	}
	durum := "sıcak"
	if soguk {
		durum = "soğuk"
	}
	fmt.Printf("ortalama (%s, %s, %d tekrar): %.1f ms\n", yontem, durum, tekrar,
		float64(toplam.Microseconds())/1000/float64(tekrar))
	return nil
}

// araRead, mmap yerine bütün dosyayı read ile parça parça okuyarak aramaktadır (M1).
func araRead(yol string, sorgu []float32, k int) ([]vektor.Sonuc, error) {
	f, err := os.Open(yol)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	tampon := make([]byte, 4096*vektorKayit) // ~6 MB, kayıt sınırına denk
	v := make([]float32, vektor.Boyut)
	var sonuclar []vektor.Sonuc
	for {
		// read eksik dönebilir; ReadFull tampon dolana (ya da dosya bitene) kadar okur
		n, err := io.ReadFull(f, tampon)
		for i := 0; i+vektorKayit <= n; i += vektorKayit {
			kayit := tampon[i : i+vektorKayit]
			id := binary.LittleEndian.Uint64(kayit[0:8])
			for j := range v {
				v[j] = math.Float32frombits(binary.LittleEndian.Uint32(kayit[8+4*j:]))
			}
			sonuclar = append(sonuclar, vektor.Sonuc{ID: id, Skor: vektor.IcCarpim(sorgu, v)})
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return vektor.EnIyiK(sonuclar, k), nil
}

// onbellektenAt, dosyanın sayfalarını sayfa önbelleğinden atmaktadır (onbellek bosalt gibi).
func onbellektenAt(yol string) error {
	f, err := os.Open(yol)
	if err != nil {
		return err
	}
	defer f.Close()
	// Kirli sayfalar atılamaz: önce diske yazdır
	if err := syscall.Fdatasync(int(f.Fd())); err != nil {
		return err
	}
	// posix_fadvise(fd, 0, 0, POSIX_FADV_DONTNEED): "bu dosyanın sayfalarına ihtiyacım yok"
	const fadvDontneed = 4
	_, _, e := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, fadvDontneed, 0, 0)
	if e != 0 {
		return e
	}
	return nil
}