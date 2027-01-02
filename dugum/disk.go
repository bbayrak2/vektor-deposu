package dugum

// ★★★ BU DOSYA SİZİN YAZACAĞINIZ KISIMDIR (Görev A: sistem çağrılarıyla diske yazma) ★★★
//
// DiskDepo, Depo arayüzünü (depo.go) diske yazarak gerçekleştirmektedir. Düğüm
// "-depo disk" parametresiyle (docker-compose.yml'de DEPO=disk) bu depoyu kullanmaktadır.
// Bütün ayrıntılar ödev dokümanının "Görev A" bölümündedir. Özet:
//
// DOSYALAR (veri klasöründe, ikisi de yalnızca sona ekleme ile yazılmaktadır):
//
//	metin.dat   [id: uint64][uzunluk: uint32][crc32: uint32][metin: uzunluk bayt]
//	vektor.dat  [id: uint64][384 × float32]            (sabit 1544 bayt)
//
//	Bütün sayılar little-endian'dır. crc32, metin baytlarının IEEE CRC32 değeridir.
//
// KAYDET (yazma sırası değiştirilmemelidir):
//
//  1. metin.dat sonuna ekleyiniz → fsync
//  2. vektor.dat sonuna ekleyiniz → fsync
//  3. Ancak bundan sonra nil döndürünüz.
//
//	Aynı id ikinci kez gelirse diske yazmadan nil döndürünüz.
//
// AÇILIŞ (kill -9 sonrası kurtarma):
//
//  1. metin.dat'ı baştan okuyunuz, her kaydın CRC'sini doğrulayınız ve bellekte
//     id → dosya ofseti haritasını kurunuz. Sondaki yarım ya da bozuk kaydı
//     ftruncate ile kesiniz.
//  2. vektor.dat boyutu 1544'ün katı değilse sondaki yarım kaydı kesiniz.
//     (metin.dat'ta olmayan id'lerin vektörleri ne olacak? Kurgulayınız.)
//  3. vektor.dat'ı mmap ile belleğe eşleyiniz.
//
// ARA:
//
//	mmap edilmiş vektor.dat üzerinde brute-force iç çarpım yapınız (vektor.IcCarpim,
//	vektor.EnIyiK hazırdır). Dosya büyüdükçe eşlemenin nasıl genişletileceğini
//	kurgulayınız ve README'de açıklayınız. Ara sürerken Kaydet gelebilmektedir.
//
// Kullanılabilecek paketler: os, syscall, golang.org/x/sys/unix, encoding/binary,
// hash/crc32, sync. Hazır veritabanı kütüphanesi kullanılamaz.

import (
	"math"     // Float32fromb'ts
	"encoding/binary" // LittleEndian
	"fmt"             // Errorf
	"os"				  // OpenFile,MkdirAll,File
	"path/filepath"		  // Join
	"sync"                // RWMutex
	"vektordeposu/vektor" // Sonuc
	"hash/crc32"      // ChecksumIEEE
	"syscall" //mmap,munmap
)
 const (
	metinBaslik = 8+4+4 //id (uint64) + uzunluk (uint32) + crc32 (uint32) = 16
	vektorKayit = 8 + vektor.Bayt // id (uint64) + 384 × float32 = 1544
)
var haritaBaslangic = 64 << 20
type DiskDepo struct {
	klasor string
	mu sync.RWMutex

	metinDosya  *os.File
	vektorDosya *os.File

	metinBoyut int64
	vektorBoyut int64

	ofset map[uint64]int64

	harita []byte
	vsayi  int}



	// AcDiskDepo, klasördeki dosyaları açmakta (yoksa oluşturmakta), kurtarma
// adımlarını uygulamakta ve depoyu kullanıma hazırlamaktadır.



func AcDiskDepo(klasor string) (*DiskDepo, error) {
	//  Klasör yoksa oluştur
	if err := os.MkdirAll(klasor, 0o755); err != nil {
		return nil, fmt.Errorf("klasör oluşturulamadı: %w", err)
	}

	//  Dosyaları aç
	flags := os.O_RDWR | os.O_CREATE | os.O_APPEND

	mf, err := os.OpenFile(filepath.Join(klasor, "metin.dat"), flags, 0o644)
	if err != nil {
		return nil, fmt.Errorf("metin.dat açılamadı: %w", err)
	}
	vf, err := os.OpenFile(filepath.Join(klasor, "vektor.dat"), flags, 0o644)
	if err != nil {
		mf.Close()
		return nil, fmt.Errorf("vektor.dat açılamadı: %w", err)
	}

	// Klasörü fsync et
	if err := klasoruSenkronla(klasor); err != nil {
		mf.Close()
		vf.Close()
		return nil, err
	}

	// Yapıyı doldur
	d := &DiskDepo{
		klasor:      klasor,
		metinDosya:  mf,
		vektorDosya: vf,
		ofset:       make(map[uint64]int64),
	}

	// Dosyanın boyutunu al
	bilgi, err := mf.Stat()
	if err != nil {
		d.Kapat()
		return nil, err
	}
	d.metinBoyut = bilgi.Size()
		vbilgi, err := vf.Stat()
	if err != nil {
		d.Kapat()
		return nil, err
	}
	d.vektorBoyut = vbilgi.Size()
		// vektor.dat'ı belleğe eşle (mmap)
	if err := d.haritaBuyut(d.vektorBoyut); err != nil {
		d.Kapat()
		return nil, err
	}
	return d, nil
}

func klasoruSenkronla(klasor string) error {
	k, err := os.Open(klasor)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.Sync()
}

func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
	// (a) Girdi kontrolü
	if len(v) != vektor.Bayt {
		return vektor.ErrBoyut
	}

	// (b) Yazma kilidi
	d.mu.Lock()
	defer d.mu.Unlock()

	// (c) Aynı id daha önce kaydedildiyse hiçbir şey yazma
	if _, var_ := d.ofset[id]; var_ {
		return nil
	}
		// Yeni vektör eşlenmiş alana sığmıyorsa alanı önce büyüt
	if d.vektorBoyut+vektorKayit > int64(len(d.harita)) {
		if err := d.haritaBuyut(d.vektorBoyut + vektorKayit); err != nil {
			return err
		}
	}

	// (d) metin.dat kaydını hazırla: [id][uzunluk][crc32][metin]
	m := []byte(metin)
	mk := make([]byte, metinBaslik+len(m))
	binary.LittleEndian.PutUint64(mk[0:8], id)
	binary.LittleEndian.PutUint32(mk[8:12], uint32(len(m)))
	binary.LittleEndian.PutUint32(mk[12:16], crc32.ChecksumIEEE(m))
	copy(mk[16:], m)

	// (e) 1. metni yaz → fsync
	if _, err := d.metinDosya.Write(mk); err != nil {
		d.geriAl()
		return fmt.Errorf("metin yazılamadı: %w", err)
	}
	if err := d.metinDosya.Sync(); err != nil {
		d.geriAl()
		return fmt.Errorf("metin fsync: %w", err)
	}

	// (f) vektor.dat kaydını hazırla: [id][1536 bayt vektör]
	vk := make([]byte, vektorKayit)
	binary.LittleEndian.PutUint64(vk[0:8], id)
	copy(vk[8:], v)

	// (g) 2. vektörü yaz → fsync
	if _, err := d.vektorDosya.Write(vk); err != nil {
		d.geriAl()
		return fmt.Errorf("vektör yazılamadı: %w", err)
	}
	if err := d.vektorDosya.Sync(); err != nil {
		d.geriAl()
		return fmt.Errorf("vektör fsync: %w", err)
	}

	// (h) 3. ikisi de diskte: bellekteki bilgileri güncelle, onay ver
	d.ofset[id] = d.metinBoyut
	d.metinBoyut += int64(len(mk))
	d.vektorBoyut += vektorKayit
	return nil
}

func (d *DiskDepo) geriAl() {
	d.metinDosya.Truncate(d.metinBoyut)
	d.vektorDosya.Truncate(d.vektorBoyut)
}

func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	// (a) Okuma kilidi: birden fazla Getir aynı anda çalışabilir
	d.mu.RLock()
	defer d.mu.RUnlock()

	// (b) Rehbere bak: kayıt yoksa "bulunamadı"
	ofs, var_ := d.ofset[id]
	if !var_ {
		return "", false, nil
	}

	// (c) Başlığı oku (pread): [id 8][uzunluk 4][crc 4]
	baslik := make([]byte, metinBaslik)
	if _, err := d.metinDosya.ReadAt(baslik, ofs); err != nil {
		return "", false, fmt.Errorf("başlık okunamadı: %w", err)
	}
	uzunluk := binary.LittleEndian.Uint32(baslik[8:12])
	crc := binary.LittleEndian.Uint32(baslik[12:16])

	// (d) Metni oku (pread): başlığın hemen arkasından
	m := make([]byte, uzunluk)
	if _, err := d.metinDosya.ReadAt(m, ofs+metinBaslik); err != nil {
		return "", false, fmt.Errorf("metin okunamadı: %w", err)
	}

	// (e) CRC kontrolü: diskteki kayıt bozulmuş mu?
	if crc32.ChecksumIEEE(m) != crc {
		return "", false, fmt.Errorf("kayıt %d bozuk (CRC tutmuyor)", id)
	}
	return string(m), true, nil
}

// haritaBuyut, vektor.dat'ı en az "gereken" bayt kadar kapsayacak biçimde
// yeniden eşlemektedir. Yalnızca yazma kilidi (Lock) altında çağrılmalıdır.
func (d *DiskDepo) haritaBuyut(gereken int64) error {
	kapasite := int64(haritaBaslangic)
	if len(d.harita) > 0 {
		kapasite = int64(len(d.harita))
	}
	for kapasite < gereken {
		kapasite *= 2
	}
	if kapasite == int64(len(d.harita)) {
		return nil // zaten yeterince büyük
	}

	// Eski eşlemeyi kaldır (munmap)
	if d.harita != nil {
		if err := syscall.Munmap(d.harita); err != nil {
			return fmt.Errorf("munmap: %w", err)
		}
		d.harita = nil
	}

	// Yeni, daha büyük eşleme (mmap). Dosyadan büyük olabilir: dosya büyüdükçe
	// yeni kayıtlar MAP_SHARED sayesinde bu alanda kendiliğinden görünür.
	h, err := syscall.Mmap(int(d.vektorDosya.Fd()), 0, int(kapasite),
		syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return fmt.Errorf("mmap: %w", err)
	}
	d.harita = h
	return nil
}


func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	// (a) Girdi kontrolü
	if len(sorgu) != vektor.Boyut {
		return nil, vektor.ErrBoyut
	}

	// (b) Okuma kilidi: arama sürerken eşleme kaldırılamaz
	d.mu.RLock()
	n := int(d.vektorBoyut / vektorKayit) // tam kayıt sayısı
	sonuclar := make([]vektor.Sonuc, 0, n)
	v := make([]float32, vektor.Boyut)

	// (c) Her vektörü eşlenmiş bellekten oku ve skorla
	for i := 0; i < n; i++ {
		kayit := d.harita[i*vektorKayit : (i+1)*vektorKayit]
		id := binary.LittleEndian.Uint64(kayit[0:8])
		for j := range v {
			v[j] = math.Float32frombits(binary.LittleEndian.Uint32(kayit[8+4*j:]))
		}
		sonuclar = append(sonuclar, vektor.Sonuc{ID: id, Skor: vektor.IcCarpim(sorgu, v)})
	}
	d.mu.RUnlock()

	// (d) En iyi k sonucu seç ve metinlerini ekle
	sonuclar = vektor.EnIyiK(sonuclar, k)
	for i := range sonuclar {
		metin, _, err := d.Getir(sonuclar[i].ID)
		if err != nil {
			return nil, err
		}
		sonuclar[i].Metin = metin
	}
	return sonuclar, nil
}

func (d *DiskDepo) Sayi() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.ofset)
}

func (d *DiskDepo) Kapat() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var ilkHata error
	if d.harita != nil {
		if err := syscall.Munmap(d.harita); err != nil {
			ilkHata = err
		}
		d.harita = nil
	}

	if d.metinDosya != nil {
		if err := d.metinDosya.Close(); err != nil && ilkHata == nil {
			ilkHata = err
		}
		d.metinDosya = nil
	}
	if d.vektorDosya != nil {
		if err := d.vektorDosya.Close(); err != nil && ilkHata == nil {
			ilkHata = err
		}
		d.vektorDosya = nil
	}
	return ilkHata
}
