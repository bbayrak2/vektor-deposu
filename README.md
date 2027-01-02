# Dağıtık Vektör Deposu — Şablon

Sistem Programlama 2026–2027 dönem ödevinin şablon reposudur. Ödevin bütün
ayrıntıları (mimari, görevler, testler, puanlama, takvim) ödev metninde
anlatılmaktadır. Bu dosyada yalnızca şablonun nasıl çalıştırıldığı yer almaktadır.

### 📄 [Ödev metni için tıklayınız](odev/ODEV-METNI.md)

- [Ödevin akışı: bir cümle sisteme nasıl girer, bir soru nasıl cevaplanır?](odev/ODEV-AKISI.md)
- [Uygulama: ödevdeki sistem çağrılarının C ve Go örnekleri](uygulama/README.md)

Şablon ilk günden uçtan uca çalışmaktadır: küme kurulmakta, masallar yüklenmekte,
sorular anlamca aranmakta ve dil modeli cevap üretmektedir. Ancak kayıtlar yalnızca
bellekte ve tek kopya tutulmaktadır; bir düğüm `kill -9` ile öldürüldüğünde kayıtlar
kaybolmaktadır. Bu eksikleri gidermek sizin görevinizdir.

## Repo nasıl kullanılmalıdır?

- Bu repo, grubun **yalnızca bir üyesi** tarafından fork'lanmalıdır (sağ üstteki
  **Fork** düğmesi). Diğer üyeler bu fork'a collaborator olarak eklenmeli
  (Settings → Collaborators) ve bütün grup aynı fork üzerinde çalışmalıdır.
- Biten ödev, fork'un `main` dalına **push** edilmeli ya da dallardan pull request
  açılarak fork'un içinde **merge** edilmelidir. Şablon repoya
  (`Omu-Ceng-Research/vektor-deposu`) pull request açılmamalıdır.
- Teslim, fork'un `main` dalına konan `v1.0` etiketiyle, en geç **3 Ocak 2027 Pazar 23.59**
  yapılmaktadır (ayrıntılar: [ödev metni, 11.1](odev/ODEV-METNI.md#111-teslim)).
- 3 ve 4 kişilik gruplar için önerilen iş bölümü ve haftalık plan
  [ödev metninin 10. bölümünde](odev/ODEV-METNI.md#10-çalışma-takvimi-ve-iş-bölümü) verilmektedir.

```bash
git clone https://github.com/<fork-sahibi>/vektor-deposu
cd vektor-deposu
# ... çalışma ...
git push origin main
git tag v1.0 && git push origin v1.0      # teslim
```

## İçindekiler

| Bileşen | Dosya | Durum |
|---|---|---|
| Küme üyeliği: katılım, kalp atışı, CANLI/OLU | `koordinator/kume.go`, `dugum/uyelik.go` | hazır |
| gRPC arayüzü ve üretilmiş kodu | `proto/kume.proto`, `kumepb/` | hazır |
| Düğümler arası mesaj (Selam) | `dugum/sunucu.go`, `dugum/uyelik.go` | hazır |
| İstemci protokolü (ADD, GET, ASK, ANSWER, STATS, QUIT) | `koordinator/protokol.go`, `koordinator/sunucu.go` | hazır |
| Embedding modeli (çocuk process, pipe) | `koordinator/embedder.go`, `cmd/sahte-embedder` | hazır |
| Dil modeli ile cevap üretme | `koordinator/uretici.go` | hazır |
| Tek komutla çalıştırma | `docker-compose.yml`, `Dockerfile`, `.env` | hazır |
| Ölçüm ve test araçları (`yuk`, `onbellek`, `strace-dugum.sh`) | `cmd/yuk`, `cmd/onbellek`, `scripts/strace-dugum.sh` | hazır |
| **Görev A:** sistem çağrılarıyla diske yazma | `dugum/disk.go` | **★ sizin** |
| **Görev B:** shard koordinasyonu, katalog | `koordinator/yerlesim.go` | **★ sizin** |
| Çökme testi scripti | `scripts/cokme-testi.sh` | **★ sizin** |
| Geçici yerine-koyucular | `dugum/bellek.go`, `koordinator/basit_yerlesim.go` | hazır, sonra kullanılmayacak |

## 1. Gereksinimler

- Docker Desktop (Windows, macOS) ya da Docker Engine (Linux)
- `go-baslangic` reposundaki ortam. İmajlar ilk çalıştırmada kendiliğinden
  indirilmektedir (toplam ~2,5 GB, bir kez).
- Docker Desktop'ta en az 4 GB bellek ayrılmış olmalıdır (Settings → Resources).

## 2. Tek komutla çalıştırma

Repo klasöründe:

```bash
docker compose up --build
```

1 koordinatör (gerçek embedding modeliyle), 5 depolama düğümü ve dil modeli
başlamaktadır. Düğümler kendiliğinden kümeye katılmakta ve birbirlerine selam
göndermektedir. Durdurmak için Ctrl+C'ye basınız.

Arka planda çalıştırmak ve günlükleri izlemek için:

```bash
docker compose up --build -d
docker compose logs -f koordinator
docker compose logs -f dugum
```

## 3. Masalınızı yükleme ve soru sorma

Grubunuza verilen `grup-NN.txt` dosyasını `veri/` klasörüne kopyalayınız. Sonra:

```bash
docker compose exec koordinator bash /kod/scripts/yukle.sh /kod/veri/grup-NN.txt
docker compose exec koordinator bash /kod/scripts/sor.sh "ASK 3 Kahramanın atının adı neydi?"
docker compose exec koordinator bash /kod/scripts/sor.sh "ANSWER 5 Kahramanın atının adı neydi?"
docker compose exec koordinator bash /kod/scripts/sor.sh STATS
```

Masalınız gelene kadar `veri/ornek-masal.txt` dosyası kullanılabilir; örnek
sorular ve beklenen cevaplar `veri/ornek-sorular.txt` dosyasındadır.
Bütün soruları tek seferde sormak ve beklenen cevabın bulunup bulunmadığını görmek için:

```bash
docker compose exec koordinator yuk soru-testi /kod/veri/ornek-sorular.txt          # yalnızca ASK
docker compose exec koordinator yuk soru-testi -answer /kod/veri/ornek-sorular.txt  # ANSWER da (yavaş)
```

Hazır `BellekDepo` ile 25 sorunun 21'inde doğru cümle ilk 5 sonuç içinde gelmektedir. Kendi
kodunuzla da aynı sonuç alınmalıdır. Kendi masalınız için aynı biçimde (`soru<TAB>beklenen`)
bir soru dosyası yazabilirsiniz.

Komutları elle yazmak için koordinatöre bağlanınız:

```bash
docker compose exec koordinator nc localhost 7000
```

Embedding modelinin metinleri nasıl sayılara çevirdiğini kümeden bağımsız görmek için:

```bash
docker compose exec koordinator vektorle /kod/veri/ornek-masal.txt
docker compose exec koordinator vektorle -sor "Değerli eşyayı kim çaldı?" /kod/veri/ornek-masal.txt
```

## 4. Kümeyle oynama

| Amaç | Komut |
|---|---|
| Düğüm sayısını 8 yapmak | `docker compose up -d --scale dugum=8` |
| 3. düğümü `kill -9` ile öldürmek | `docker kill -s KILL vektor-deposu-dugum-3` |
| 3. düğümü yeniden başlatmak | `docker start vektor-deposu-dugum-3` |
| Koordinatörü öldürmek | `docker kill -s KILL vektor-deposu-koordinator-1` |
| Embedder'ı öldürmek | `docker compose exec koordinator pkill -9 -f model-embedder` |
| 3. düğümün sistem çağrılarını izlemek | `docker compose exec --index 3 dugum sh -c 'strace -f -p $(pidof dugum)'` |
| 3. düğümün veri klasörüne bakmak | `docker compose exec --index 3 dugum ls -l /veri/dugum-3` |
| Kümeyi durdurmak (veriler kalır) | `docker compose down` |
| Kümeyi verileriyle birlikte silmek | `docker compose down -v` |

### 4.1 Ölçüm araçları

Ölçümler (ödev metni, bölüm 8) için şu araçlar hazır verilmektedir. Yük ölçümlerinde
`.env` dosyasında `EMBEDDER=sahte-embedder` kullanınız; gerçek model cümle başına 30–100 ms
harcadığı için sizin kodunuzun süresini gölgelemektedir.

| Amaç | Komut | Ölçüm |
|---|---|---|
| 10.000 ADD gönderip saniyedeki ADD sayısını ve gecikmeyi ölçmek | `docker compose exec koordinator yuk ekle -n 10000 -es 8` | M2 |
| 100 ASK gönderip gecikme dağılımını ölçmek | `docker compose exec koordinator yuk sor -n 100 -k 10` | M1, M4 |
| Bir düğümün sistem çağrılarını bir komut süresince saymak | `bash scripts/strace-dugum.sh 1 yuk ekle -n 1000 -es 1` | M3 |
| Bir dosyanın yüzde kaçının sayfa önbelleğinde olduğunu görmek | `docker compose exec --index 1 dugum onbellek durum /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir dosyayı önbellekten atmak (soğuk önbellek; root gerekmez) | `docker compose exec --index 1 dugum onbellek bosalt /veri/dugum-1/vektor.dat` | M1, M5 |
| Bir komutun süresini, CPU zamanını ve page fault sayılarını görmek | `/usr/bin/time -v <komut>` | M1, M5 |

- `yuk ekle` her seferinde aynı cümleleri üretmektedir (`-tohum`); id'ler `-ilk` ile verilmektedir. Aynı id ikinci kez gönderilirse `ERROR VAR` alınmaktadır.
- `yuk` bilgisayarınızdan da çalıştırılabilmektedir: `go run ./cmd/yuk -adres 127.0.0.1:7000 sor -n 100`.
- `onbellek bosalt`, `posix_fadvise(POSIX_FADV_DONTNEED)` ile yalnızca verilen dosyanın sayfalarını atmaktadır; `echo 3 > /proc/sys/vm/drop_caches` gibi bütün sistemi etkilememekte ve Docker Desktop'ta da çalışmaktadır. Ardından `onbellek durum` ile %0'a indiği doğrulanmalıdır.
- `strace-dugum.sh` çıktısı `strace-dugum-<no>.txt` dosyasına da yazılmaktadır. R=2 ve 5 düğümde her kayıt yalnızca 2 düğüme gittiği için seçilen düğüm isteklerin bir kısmını görmektedir.

## 5. Ayarlar

`.env` (docker compose kendiliğinden okumaktadır):

| Değişken | Değerler |
|---|---|
| `DUGUM_SAYISI` | düğüm sayısı (varsayılan 5) |
| `DEPO` | `bellek` (hazır) · `disk` (Görev A) |
| `EMBEDDER` | `model-embedder` (gerçek model) · `sahte-embedder` (testler, hızlı ve deterministik) |

`kume.conf` (koordinatör):

| Değişken | Değerler |
|---|---|
| `KOPYA` | her kaydın kaç düğümde saklanacağı, R (varsayılan 2) |
| `YERLESIM` | `basit` (hazır) · `shard` (Görev B) |

Ayar değiştirildikten sonra `docker compose up --build -d` komutunu tekrar çalıştırınız.

## 6. Geliştirme döngüsü

Kodu değiştirdikten sonra yalnızca şu komut yeterlidir; değişen imajlar yeniden
derlenmekte ve değişen konteynerler yeniden başlatılmaktadır:

```bash
docker compose up --build -d
```

Docker Compose olmadan, process'ler hâlinde (strace ve `kill -9` denemeleri için
en kolay yol) `go-baslangic` ortamının içinde:

```bash
bash scripts/yerel-kume.sh 3 disk        # 1 koordinatör + 3 düğüm, sahte-embedder ile
kill -9 $(cat veri/log/dugum-2.pid)
strace -f -e trace=write,fsync -p $(cat veri/log/dugum-1.pid)
bash scripts/yerel-kume.sh durdur
```

## 7. Grupta çok makineli çalıştırma

Gruplar 3–4 kişiden oluşmaktadır; sistem en az iki makinede çalıştırılmaktadır.
Makineler iki türe ayrılmaktadır:

| Makine | Sayı | Çalışan | Script |
|---|---|---|---|
| Dil modeli makinesi | 1 | llama.cpp sunucusu (port 8081) | `scripts/dil-modeli.sh` |
| Küme makineleri | en az 1 | koordinatör (yalnızca birinde, port 7000/7001) ve düğümler (port 7101–7109) | `scripts/kume-makinesi.sh` |

**Her grup dil modelini kendi bilgisayarlarından birinde çalıştırmaktadır;** bölüm
tarafından ortak bir dil modeli sunucusu verilmemektedir. Ekran kartı
gerekmemektedir: Qwen3.5-4B (`orta`) yalnızca işlemciyle de çalışmaktadır (dizüstü
bir işlemcide bir cevap yaklaşık 10–30 saniye). **Dil modeli makinesi olarak belleği
en fazla olan (en az 8 GB) bilgisayarı seçiniz.** Grupta NVIDIA ekran kartlı bir
bilgisayar varsa o seçilip 9B modeli (`buyuk --gpu`) kullanılabilmektedir. Grup
sayısına göre dağılım şöyledir:

| Grup | Dil modeli makinesi | Küme makineleri |
|---|---|---|
| 3 kişi | A | B: koordinatör ve düğümler; C: düğümler |
| 4 kişi | A | B: koordinatör ve düğümler; C ve D: düğümler |

Dil modeli makinesi de isterse düğüm çalıştırabilmektedir (düğümler az bellek
kullanmaktadır). Bütün makineler aynı ağda olmalı ve güvenlik duvarı ilgili
portlara izin vermelidir.

### 7.1 Dil modeli makinesi

```bash
bash scripts/dil-modeli.sh kucuk         # Qwen3.5-0.8B, indirme yok, ~1,5 GB RAM
bash scripts/dil-modeli.sh orta          # Qwen3.5-4B, ~3 GB bir kez indirilir, ~4 GB RAM (önerilen)
bash scripts/dil-modeli.sh buyuk --gpu   # Qwen3.5-9B, ~5,7 GB, NVIDIA ekran kartıyla
```

Script modeli indirmekte (SHA-256 ile doğrulamaktadır), sunucuyu başlatmakta,
bir deneme sorusu göndermekte ve koordinatör makinesinde çalıştırılacak komutu
basmaktadır. Sunucu arka planda çalışmaya devam etmektedir:

```bash
bash scripts/dil-modeli.sh dene          # bir soru gönderip süresini ölçer
docker logs -f vektor-dil-modeli         # günlükler
bash scripts/dil-modeli.sh durdur
```

### 7.2 Küme makineleri

Koordinatör makinesinde (dil modeli 10.0.0.7'de çalışıyorsa):

```bash
bash scripts/kume-makinesi.sh koordinator 10.0.0.7
```

Her düğüm **ayrı bir terminalde** başlatılmaktadır; koordinatör makinesi de
düğüm çalıştırabilmektedir. Koordinatörün IP'si 10.0.0.5 ise:

```bash
bash scripts/kume-makinesi.sh dugum 10.0.0.5 1     # 1. terminal
bash scripts/kume-makinesi.sh dugum 10.0.0.5 2     # 2. terminal
```

Düğümün adı makinenin IP'sinin son sayısından ve düğüm numarasından
oluşmaktadır: 10.0.0.12 makinesindeki 2. düğüm `dugum-122` adını almakta ve
7102 portunu dinlemektedir. Aynı komut tekrar çalıştırıldığında düğüm aynı
kimlikle ve aynı veri klasörüyle kümeye geri dönmektedir.

| Amaç | Komut |
|---|---|
| Düğümü `kill -9` ile öldürmek | `docker kill -s KILL dugum-122` |
| Düğümü düzgünce durdurmak | düğümün terminalinde Ctrl+C |
| Düğümün sistem çağrılarını izlemek | `docker exec dugum-122 sh -c 'strace -f -p $(pidof dugum)'` |
| Bu makinedeki kümeyi durdurmak | `bash scripts/kume-makinesi.sh durdur` |

Depo türü `.env` dosyasındaki `DEPO` değişkeninden alınmaktadır. IP
kendiliğinden bulunamazsa (Windows/WSL'de) `ipconfig` ile bakılan adres
verilmelidir:

```bash
IP=10.0.0.12 bash scripts/kume-makinesi.sh dugum 10.0.0.5 1
```

Tek başına geliştirme yaparken (dil modeli makinesine erişim yokken) koordinatör
`yok` ile başlatılabilmektedir; o durumda ANSWER dışındaki bütün komutlar
çalışmaktadır:

```bash
bash scripts/kume-makinesi.sh koordinator yok
```

## 8. gRPC kodunun yeniden üretilmesi

`proto/kume.proto` değiştirilirse `kumepb/` yeniden üretilmelidir. `protoc`,
`protoc-gen-go` ve `protoc-gen-go-grpc` kurulu bir ortamda:

```bash
protoc --go_out=. --go_opt=module=vektordeposu --go-grpc_out=. --go-grpc_opt=module=vektordeposu proto/kume.proto
```

Değişikliğin gerekçesi README'nize yazılmalıdır.


## Görev A: Yazma ve arama (Burak)

### Tasarım kararları

**Dosya biçimi ve yazma sırası.** Her düğüm iki dosya tutmaktadır; ikisine de yalnızca sona ekleme yapılmaktadır (`O_APPEND`) ve bütün sayılar little-endian yazılmaktadır.

| Dosya | Kayıt | Boyut |
|---|---|---|
| `metin.dat` | id (8) · uzunluk (4) · CRC32 (4) · metin | 16 bayt + metin |
| `vektor.dat` | id (8) · 384 × float32 (1536) | 1544 bayt (sabit) |

`Kaydet` sırası: metin kaydı tek `write` ile yazılır → `fsync` → vektör kaydı tek `write` ile yazılır → `fsync` → bellekteki id → ofset haritası güncellenir → `nil` döner. Metin önce yazılmaktadır, çünkü arama `vektor.dat` üzerinde yapılmaktadır: bu sırayla `vektor.dat` içindeki her vektörün metni diskte zaten bulunmaktadır. Aradaki `fsync`, çekirdeğin iki yazmayı ters sırada diske indirmesini engellemektedir. Aynı id ikinci kez gelirse hiçbir şey yazılmadan `nil` döndürülmektedir (idempotent). Bir `write` ya da `fsync` hata verirse iki dosya `ftruncate` ile son sağlam kaydın sonuna kesilmektedir; böylece sonraki kayıt yarım bir parçanın arkasına yazılmamaktadır. Yeni oluşturulan dosyaların adının kalıcı olması için açılışta veri klasörü de `fsync` edilmektedir.

**Okuma (`Getir`).** id → ofset haritasından kaydın yeri bulunur, önce 16 baytlık başlık sonra metin `pread` ile okunur ve CRC yeniden hesaplanarak karşılaştırılır. `read` yerine `pread` kullanılmaktadır, çünkü `pread` dosyanın ortak imlecini değiştirmemektedir; eşzamanlı `Getir` çağrıları birbirinin okuma yerini bozmamaktadır.

**Arama (`Ara`) ve eşlemenin büyütülmesi.** `vektor.dat`, `mmap(PROT_READ, MAP_SHARED)` ile belleğe eşlenmektedir. Eşlenen alan dosyadan büyük tutulmaktadır: ilk alan 64 MB'tır ve dosya bu alanı aşınca alan iki katına çıkarılmaktadır (64 → 128 → 256 MB …). `MAP_SHARED` sayesinde `write` ile dosyaya eklenen kayıtlar aynı sayfa önbelleğini paylaşan eşlemede kendiliğinden görünmektedir; bu yüzden her `Kaydet`'te yeniden eşleme gerekmemektedir. 1.000.000 vektör (1,5 GB) için yalnızca 5 kez yeniden eşleme yapılmaktadır. Ayrılan alan yalnızca adres alanıdır; sayfalar ancak okunduklarında belleğe gelmektedir. Dosya boşken de eşleme yapılabilmektedir (dosyadan büyük bir alan eşlemek serbesttir; yalnızca dosya sonunu geçen sayfalara dokunulmamaktadır).

**Eşzamanlılık.** Depoda tek bir `sync.RWMutex` vardır. `Kaydet` (ve dolayısıyla yeniden eşleme: `munmap` + `mmap`) yazma kilidi, `Ara` ve `Getir` okuma kilidi almaktadır. Böylece birçok arama aynı anda çalışabilmekte, fakat bir arama eski eşlemeyi okurken eşleme asla kaldırılmamaktadır. `Ara`, tam kayıt sayısını (`vektorBoyut / 1544`) kilit altında okumakta, sonunda kalmış olabilecek yarım bir kaydı tam bölme sayesinde dışarıda bırakmaktadır. En iyi k sonuç seçildikten sonra kilit bırakılmakta ve yalnızca bu k kaydın metni `Getir` ile okunmaktadır. Eşzamanlı `Kaydet` ve `Ara`, Go'nun yarış dedektörüyle (`go test -race`) denenmiş ve sorun bulunmamıştır.

Doğrulama: `DEPO=disk` ile `yuk soru-testi` sonucu **21 / 25**'tir; hazır `BellekDepo` ile alınan sonuçla aynıdır.

### Ölçüm ortamı

| | |
|---|---|
| İşlemci | 12th Gen Intel Core i5-12450H (8 çekirdek, 12 iş parçacığı) |
| Bellek | 16 GB (15,7 GB kullanılabilir) |
| Disk | NVMe SSD: MSI M450 500 GB ve Crucial P3 Plus 500 GB |
| İşletim sistemi | Windows 11 Home (10.0.26300) |
| Çalışma ortamı | **Docker Desktop** 29.10.1, WSL2 arka ucu; konteyner çekirdeği Linux 6.18.58.1-microsoft-standard-WSL2 |

Ölçümler Docker Desktop'ta alınmıştır. Konteynerlerin diski, Windows üzerinde duran bir sanal disk dosyasıdır; bu yüzden disk süreleri doğrudan Linux'ta alınacak değerlerden farklı olabilir.

### T5 ve M1: 1.000.000 vektörle arama

**Yükleme.** 1.000.000 kayıt `Kaydet` ile yüklenseydi 2.000.000 `fsync` gerekirdi. Bu yüzden kayıtlar, `DiskDepo`'nun dosya biçimiyle birebir aynı biçimde `cmd/milyon` programıyla doğrudan yazılmış ve en sonda bir kez `fsync` edilmiştir (ödev metninde yükleme yönteminin serbest bırakıldığı belirtilmektedir). Vektörler sabit tohumlu rastgele sayılardan üretilmektedir; her çalıştırmada aynı veri oluşmaktadır. Yükleme 30,4 saniye sürmüştür (1544 MB).

**Yöntem.** `cmd/milyon ara`, aynı sorgu vektörüyle `ASK 10` aramasını iki yöntemle yapmaktadır:

- `mmap`: `DiskDepo.Ara` (T5 bu yöntemle ölçülmüştür).
- `read`: `mmap` olmadan, `vektor.dat` 6 MB'lık (4096 kayıtlık) parçalar hâlinde `read` ile okunarak (`io.ReadFull`, çünkü tek `read` eksik dönebilmektedir).

Sıcak ölçümden önce bir kez ısıtma araması yapılmaktadır. Soğuk ölçümde her aramadan önce dosya sayfa önbelleğinden atılmaktadır (`fdatasync` + `posix_fadvise(POSIX_FADV_DONTNEED)`, hazır `onbellek bosalt` aracının yaptığı gibi); `mmap` yönteminde önce eşleme kaldırılmaktadır, çünkü eşlenmiş sayfalar önbellekten atılamamaktadır. Page fault sayıları her aramanın öncesinde ve sonrasında `getrusage(RUSAGE_SELF)` ile alınmaktadır. Her durum 3 kez ölçülmüştür.

```bash
docker compose exec --index 1 dugum milyon yukle -klasor /veri/milyon
docker compose exec --index 1 dugum milyon ara -klasor /veri/milyon -yontem mmap
docker compose exec --index 1 dugum milyon ara -klasor /veri/milyon -yontem read
docker compose exec --index 1 dugum milyon ara -klasor /veri/milyon -yontem mmap -soguk
docker compose exec --index 1 dugum milyon ara -klasor /veri/milyon -yontem read -soguk
```

**Sonuçlar** (3 tekrarın ortalaması; parantez içinde tekrarlar)

| Yöntem | Sıcak önbellek | Soğuk önbellek |
|---|---|---|
| `mmap` | **710,1 ms** (728,0 · 703,1 · 699,1) | 2443,3 ms (2800,9 · 2351,6 · 2177,3) |
| `read` | 787,3 ms (851,1 · 725,4 · 785,3) | **1626,6 ms** (1684,7 · 1570,8 · 1624,3) |

| Yöntem | Minor fault (sıcak, 1. / 2. / 3.) | Minor fault (soğuk) | Major fault |
|---|---|---|---|
| `mmap` | 15817 / 49 / 19 | 17077 / 16931 / 1167 | 0 |
| `read` | 23338 / 16226 / 20250 | 30965 / 31100 / 15513 | 0 |

**T5:** `mmap` ile sıcak önbellekte `ASK 10` ortalama **710 ms** sürmektedir; sınır olan 2 saniyenin altındadır. ✅

### M1 yorumu

**Sıcak önbellekte `mmap` yaklaşık %10 daha hızlıdır (710 ve 787 ms).** Dosya her iki durumda da sayfa önbelleğindedir. `read`, her aramada 1,5 GB'ı sayfa önbelleğinden programın tamponuna kopyalamakta ve bunun için yaklaşık 250 `read` çağrısı yapmaktadır. `mmap` ile program sayfa önbelleğini doğrudan okumakta, kopya yapılmamaktadır. Fark büyük değildir, çünkü her iki yöntemde de sürenin çoğunu 1.000.000 × 384 çarpma–toplama işlemi almaktadır.

**`mmap`'in ilk aramasında ~15.800 minor fault vardır, sonraki aramalarda neredeyse hiç yoktur.** `mmap` başlangıçta yalnızca adres alanı ayırmaktadır. İlk aramada her sayfaya ilk dokunuşta çekirdek, önbellekteki sayfayı sürecin sayfa tablosuna bağlamaktadır; sayfa zaten bellekte olduğu için diske gidilmemekte ve fault "minor" sayılmaktadır. Çekirdek bir fault'ta komşu sayfaları da birlikte bağladığı için sayı, dosyanın ~377.000 sayfasından çok daha azdır. Bağlantılar kurulduktan sonra ikinci ve üçüncü aramada fault oluşmamaktadır.

**`read`'deki ~16–23 bin minor fault dosyadan değil, bellek ayırmadan gelmektedir.** `read` yöntemi her aramada 6 MB'lık tamponu ve sonuç dizisini yeniden ayırmaktadır; yeni ayrılan her bellek sayfasına ilk dokunuş bir minor fault'tur.

**Soğuk önbellekte ise `read` daha hızlıdır (1627 ve 2443 ms).** İki yöntem de 1,5 GB'ı diskten okumak zorundadır, fakat çekirdeğe bunu farklı biçimde bildirmektedir. `read` her çağrıda açıkça 6 MB istemektedir; çekirdek büyük ve sıralı bir okuma yapıldığını bildiği için diskten büyük parçalarla ve önden okuyarak (readahead) getirmektedir. `mmap`'te ise çekirdek ihtiyacı ancak bir page fault oluşunca öğrenmektedir; fault'a dayalı önden okuma daha küçük parçalarla yapılmakta ve her sayfa için ayrıca sayfa tablosu kurulmaktadır. Dosya bir kez baştan sona okunacaksa ve bellekte değilse `read`'in büyük istekleri daha verimlidir; dosya bellekteyken bu avantaj ortadan kalkmakta ve `mmap`'in kopyasız okuması öne geçmektedir.

**Soğukta major fault sayısı 0'dır.** Major fault, sürecin bir sayfaya dokunduğunda diskten okunmasını beklediği durumdur. Arama dosyayı baştan sona sırayla okuduğu için çekirdek sayfaları önceden okumakta (readahead); süreç bir sayfaya geldiğinde sayfa çoğunlukla bellekte olmakta ve fault minor sayılmaktadır. Disk okumasının maliyeti sürede açıkça görülmektedir (710 → 2443 ms), fakat süreç bu okumayı fault içinde beklemediği için major fault olarak sayılmamaktadır. Docker Desktop'ın sanal diskinin Windows tarafında önbelleğe alınması da bu sonuca katkıda bulunabilir.

### M3: Sistem çağrısı sayımı (`strace -c -f`)

**Yöntem.** Kümede tek düğüm çalıştırılmıştır (`--scale dugum=1`), böylece 1.000 kaydın ve 100 aramanın tamamı aynı düğüme gitmektedir. `EMBEDDER=sahte-embedder`, `DEPO=disk`. Hazır `strace-dugum.sh` script'i düğümün bütün iş parçacıklarına (`-f`) bağlanmakta, komut bitince ayrılmakta ve özet tabloyu (`-c`) basmaktadır. Windows'ta Git Bash ile çalıştırılmıştır (`MSYS_NO_PATHCONV=1`, Git Bash'in `/tmp/...` yollarını Windows yoluna çevirmemesi için).

```bash
docker compose up -d --build --scale dugum=1
bash scripts/strace-dugum.sh 1 sh -c "yuk ekle -n 1000 -es 1 && yuk sor -n 100 -k 10"
```

**Sonuç** (önemli satırlar; tam tablo `strace-dugum-1.txt` dosyasındadır)

| Çağrı | Sayı | Hata | Çağrı başına (µs) |
|---|---|---|---|
| `futex` | 10524 | 513 | 691 |
| `nanosleep` | 17930 | 2 | 90 |
| `epoll_pwait` | 6191 | 1 | 222 |
| **`fsync`** | **2000** | 0 | 366 |
| **`write`** | **4781** | 0 | 72 |
| `read` | 6023 | 2713 | 29 |
| **`pread64`** | **2017** | 0 | 9 |
| `tgkill` / `getpid` / `rt_sigreturn` | 272 / 272 / 272 | 0 / 0 / 6 | — |
| `mmap` | 17 | 0 | 101 |
| Toplam | 50528 | 3236 | — |

### M3 yorumu

**`DiskDepo`'dan gelen çağrılar beklenen sayılarla tutmaktadır:**

| Çağrı | Beklenen | Gözlenen | Açıklama |
|---|---|---|---|
| `fsync` | 1000 × 2 = 2000 | 2000 | Her `Kaydet`'te biri metinden, biri vektörden sonra. Hiçbir kayıt `fsync` yapılmadan onaylanmamıştır. |
| `pread64` | 100 × 10 × 2 = 2000 | 2017 | Her `ASK 10`'da en iyi 10 sonucun metni `Getir` ile okunmakta, `Getir` de kayıt başına iki `pread` yapmaktadır (başlık, metin). Kalan 17 çağrı `DiskDepo`'dan gelmemektedir. |
| `write` (dosya) | 1000 × 2 = 2000 | 4781 (toplam) | Her kayıt tek `write` ile yazılmaktadır (bir metin, bir vektör). Kalan ~2800 `write` ağ içindir: gRPC cevapları ve kalp atışları da soketlere `write` ile gönderilmektedir. |
| Vektör okuma | 0 | 0 | 100 arama boyunca vektörleri okumak için hiç `read` yapılmamıştır; vektörler `mmap` ile eşlenmiş bellekten doğrudan okunmaktadır. |
| `mmap` (`vektor.dat`) | 0 | — | Eşleme düğüm açılırken, `strace` bağlanmadan önce yapılmıştır. 1000 kayıt (1,5 MB) ilk 64 MB'lık alana sığdığı için yeniden eşleme gerekmemiştir. Görülen 17 `mmap` Go'nun bellek ayırmasındandır. |

**Go çalışma zamanından ve ağdan gelen çağrılar:** `futex`, goroutine'lerin uyutulması ve uyandırılması içindir (kilitler, kanallar, zamanlayıcı). `nanosleep`, Go'nun arka plandaki izleme iş parçacığının (sysmon) düzenli kısa uyumalarıdır. `epoll_pwait`, Go'nun ağ katmanının bütün soketleri tek bir `epoll` ile beklemesidir. `read` çağrılarının 2713'ü `EAGAIN` hatasıyla dönmüştür: Go soketleri bloklamayan modda kullanmakta, veri yoksa `read` hemen dönmekte ve `epoll` ile beklemeye geçilmektedir. `tgkill` / `getpid` / `rt_sigreturn` üçlüsü, Go'nun uzun süre çalışan bir goroutine'i kesmek için iş parçacığına sinyal göndermesidir.

**`% time` sütunu** CPU süresini değil, çağrı içinde geçen toplam süreyi göstermektedir; `futex`, `nanosleep` ve `epoll_pwait` oranlarının yüksek olması iş parçacıklarının çoğunlukla beklediğini göstermektedir. `fsync` çağrısı başına 366 µs ise gerçek bir maliyettir: disk yazmayı tamamladığını onaylayana kadar beklenmektedir. `strace` her çağrıyı yakaladığı için süreci yavaşlatmaktadır; bu ölçümdeki ADD hızı (61,4 ADD/sn) bu yüzden hız ölçümü olarak kullanılmamalıdır.
