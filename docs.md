# Fitur Rekomendasi Produk Serupa — Dokumentasi Teknis

## Daftar Isi
1. [Apa itu Elasticsearch?](#1-apa-itu-elasticsearch)
2. [Mengapa Elasticsearch untuk Rekomendasi?](#2-mengapa-elasticsearch-untuk-rekomendasi)
3. [Arsitektur Sistem](#3-arsitektur-sistem)
4. [Pola Sinkronisasi Data (Write-Through)](#4-pola-sinkronisasi-data-write-through)
5. [Index Mapping — Struktur Dokumen ES](#5-index-mapping--struktur-dokumen-es)
6. [Algoritma More Like This (MLT)](#6-algoritma-more-like-this-mlt)
7. [Query Elasticsearch yang Dipakai](#7-query-elasticsearch-yang-dipakai)
8. [Alur Request Lengkap](#8-alur-request-lengkap)
9. [API Endpoint](#9-api-endpoint)
10. [Standar Industri — Apa yang Dilakukan Sistem Production?](#10-standar-industri--apa-yang-dilakukan-sistem-production)
11. [Keterbatasan Implementasi Ini](#11-keterbatasan-implementasi-ini)

---

## 1. Apa itu Elasticsearch?

Elasticsearch (ES) adalah **search engine terdistribusi** yang berbasis Apache Lucene. Berbeda dengan database relasional seperti MySQL, ES dirancang khusus untuk:

- **Full-text search** — mencari teks secara semantik, bukan exact-match
- **Relevance scoring** — mengurutkan hasil berdasarkan seberapa relevan dengan query
- **Analisis teks** — memahami sinonim, stemming, stopwords
- **Pencarian real-time** — dokumen dapat dicari segera setelah diindeks

### Konsep Dasar ES

| Konsep ES       | Analogi di MySQL       | Penjelasan                                  |
|-----------------|------------------------|---------------------------------------------|
| Index           | Table                  | Tempat menyimpan kumpulan dokumen           |
| Document        | Row                    | Satu unit data (format JSON)                |
| Field           | Column                 | Satu atribut dalam dokumen                  |
| Mapping         | Schema / DDL           | Definisi tipe data tiap field               |
| Shard           | Partition              | Potongan index untuk distribusi data        |
| Analyzer        | Tidak ada padanannya   | Proses tokenisasi + normalisasi teks        |

### Apa itu Analyzer?

Saat teks diindeks, ES melewatinya melalui **analyzer**:

```
Input: "Baju Batik Premium Warna Merah"
         ↓ tokenizer
       ["Baju", "Batik", "Premium", "Warna", "Merah"]
         ↓ token filter (lowercase)
       ["baju", "batik", "premium", "warna", "merah"]
         ↓ disimpan dalam inverted index
```

**Inverted index** adalah struktur data yang memetakan setiap kata ke daftar dokumen yang mengandungnya — mirip seperti indeks di belakang buku teks. Inilah yang membuat ES sangat cepat untuk pencarian teks.

---

## 2. Mengapa Elasticsearch untuk Rekomendasi?

MySQL (atau database SQL umumnya) **tidak cocok** untuk rekomendasi berbasis kemiripan teks karena:

- `LIKE '%kata%'` tidak bisa mengukur *seberapa mirip* dua teks
- Tidak ada konsep relevance score
- Tidak bisa melakukan analisis statistik pada corpus dokumen

Elasticsearch memberikan:

1. **TF-IDF / BM25 scoring** — mengukur kepentingan sebuah kata dalam konteks seluruh koleksi dokumen
2. **More Like This (MLT)** — query khusus untuk mencari dokumen yang "mirip" dengan dokumen sumber
3. **Field boosting** — bisa memberi bobot lebih pada field tertentu (misal: sama kategori = lebih relevan)

---

## 3. Arsitektur Sistem

### Komponen

```
┌──────────┐     CREATE/UPDATE/DELETE     ┌─────────────┐
│  Client  │ ──────────────────────────▶ │   Backend   │
│  (HTTP)  │                              │  (Go/Gin)   │
│          │ ◀──────────────────────────  │             │
│          │     GET recommendations      │             │
└──────────┘                              └──────┬──────┘
                                                 │
                                    ┌────────────▼────────────┐
                                    │        Gateway          │
                                    │   (data layer)          │
                                    └────┬──────┬─────────────┘
                                         │      │
                              ┌──────────▼─┐  ┌─▼──────────────┐
                              │   MySQL    │  │ Elasticsearch  │
                              │ (source of │  │ (search index) │
                              │  truth)    │  │                │
                              └────────────┘  └────────────────┘
                                         │
                              ┌──────────▼─┐
                              │   Redis    │
                              │  (cache)   │
                              └────────────┘
```

### Prinsip Penting: MySQL sebagai Source of Truth

- **MySQL** menyimpan data definitif — jika ES dan MySQL berbeda, MySQL yang benar
- **Elasticsearch** adalah *secondary store* — hanya untuk keperluan search
- **Redis** adalah cache untuk mempercepat baca data MySQL

---

## 4. Pola Sinkronisasi Data (Write-Through)

Implementasi ini menggunakan pola **Write-Through Sync** (atau Dual-Write):

```
Client ──▶ POST /products
              │
              ▼
         [Use Case: productdatacreate]
              │
              ▼
         [Gateway.SaveProduct]
              │
        ┌─────┴──────────────────────────┐
        │                                │
        ▼                                ▼
   INSERT MySQL                   Fetch full product
   (dengan JOIN TypeProduct)
        │
        ▼
   indexProduct(ES)   ◀──── dokumen dikirim ke ES
        │
        ▼
   Cache invalidated (Redis)
```

### Kenapa Fetch Full Product Setelah Insert?

Saat produk dibuat, kita perlu `type_product_name` (nama kategori) untuk disimpan ke ES agar hasil rekomendasi memiliki informasi lengkap. Tapi saat INSERT, kita hanya punya `type_product_id`. Maka setelah INSERT berhasil, kita lakukan satu SELECT dengan JOIN untuk mendapat data lengkap, lalu baru diindeks ke ES.

### Behavior pada Kegagalan ES

ES adalah fitur opsional — jika ES tidak tersedia atau indexing gagal:
- **Error dicatat di log** (tidak di-propagate)
- **Operasi CRUD tetap berhasil** (MySQL dan Redis tidak terpengaruh)
- Rekomendasi akan mengembalikan list kosong

Ini disebut **graceful degradation** — sistem tetap berfungsi meski sebagian fitur tidak tersedia.

### Kapan Sinkronisasi Terjadi?

| Event                   | Aksi di ES                      |
|-------------------------|---------------------------------|
| `POST /products`        | `IndexRequest` (upsert dokumen) |
| `PUT /products/:id`     | `IndexRequest` (upsert dokumen) |
| `DELETE /products/:id`  | `DeleteRequest` (hapus dokumen) |

---

## 5. Index Mapping — Struktur Dokumen ES

Sebelum menyimpan dokumen, ES perlu tahu **tipe data** setiap field (mapping). Ini dibuat otomatis saat gateway startup pertama kali:

```json
{
  "mappings": {
    "properties": {
      "id":                {"type": "long"},
      "sku":               {"type": "keyword"},
      "name":              {"type": "text", "analyzer": "standard"},
      "type_product_id":   {"type": "long"},
      "type_product_name": {"type": "keyword"},
      "description":       {"type": "text", "analyzer": "standard"},
      "unit":              {"type": "keyword"},
      "stock":             {"type": "long"},
      "price":             {"type": "double"}
    }
  }
}
```

### Perbedaan `text` vs `keyword`

| Tipe      | Dianalisis? | Cocok untuk              | Contoh                  |
|-----------|-------------|--------------------------|-------------------------|
| `text`    | Ya          | Full-text search / MLT   | name, description       |
| `keyword` | Tidak        | Exact match, filter, sort | sku, unit, type_name   |
| `long`    | Tidak        | Numerik / range filter   | id, stock, price        |

Field `name` dan `description` menggunakan `text` karena inilah yang dianalisis untuk MLT. Field seperti `type_product_id` menggunakan `long` untuk filter numerik yang presisi.

---

## 6. Algoritma More Like This (MLT)

MLT adalah algoritma yang bekerja dalam dua tahap:

### Tahap 1 — Ekstraksi Term

ES mengambil dokumen sumber (produk yang sedang dilihat user) dan menganalisis field `name` dan `description`:

```
Produk sumber: "Sepatu Lari Nike Air Max Warna Hitam"
               ↓ tokenize + lowercase
Term diekstrak: ["sepatu", "lari", "nike", "air", "max", "warna", "hitam"]
               ↓ filter berdasarkan statistik (TF-IDF)
Term signifikan: ["sepatu", "lari", "nike", "air"]  ← kata umum dibuang
```

Parameter yang mengontrol tahap ini:
- `min_term_freq: 1` — term harus muncul minimal 1x di dokumen sumber
- `min_doc_freq: 1` — term harus ada di minimal 1 dokumen lain di index
- `max_query_terms: 12` — maksimal 12 term yang digunakan untuk query

### Tahap 2 — Pencarian Dokumen Mirip

Dari term yang diekstrak, ES membangun query boolean internal dan mencari dokumen lain yang mengandung term-term tersebut, diurutkan berdasarkan **BM25 score** (skor relevansi).

### Apa itu BM25?

BM25 (Best Match 25) adalah algoritma scoring yang mempertimbangkan:
1. **Term Frequency (TF)** — seberapa sering kata muncul di dokumen
2. **Inverse Document Frequency (IDF)** — kata yang langka di semua dokumen lebih "berharga"
3. **Document Length Normalization** — dokumen panjang tidak selalu lebih relevan dari dokumen pendek

Rumus sederhananya: semakin jarang sebuah kata di seluruh index tapi sering muncul di dokumen tertentu, semakin tinggi skor dokumen tersebut untuk kata itu.

---

## 7. Query Elasticsearch yang Dipakai

```json
{
  "query": {
    "bool": {
      "must": [{
        "more_like_this": {
          "fields": ["name", "description"],
          "like": [{"_index": "products", "_id": "123"}],
          "min_term_freq": 1,
          "min_doc_freq": 1,
          "max_query_terms": 12
        }
      }],
      "should": [{
        "term": {
          "type_product_id": {"value": 5, "boost": 2.0}
        }
      }],
      "must_not": [{
        "ids": {"values": ["123"]}
      }]
    }
  },
  "size": 5
}
```

### Penjelasan Setiap Bagian

#### `bool` query
Boolean query menggabungkan beberapa kondisi dengan operator logika:

| Klausa      | Artinya                                   | Efek pada score |
|-------------|-------------------------------------------|-----------------|
| `must`      | Wajib terpenuhi (AND)                     | Mempengaruhi score |
| `should`    | Opsional — bonus jika terpenuhi (OR)      | Menambah score  |
| `must_not`  | Wajib TIDAK terpenuhi (NOT)               | Tidak ada score |

#### `more_like_this` (dalam `must`)
- `fields` — field mana yang dianalisis untuk kemiripan
- `like: [{"_index": ..., "_id": "123"}]` — referensi ke dokumen sumber; ES mengambil sendiri teksnya dari index
- MLT **wajib** ada hasil agar dokumen masuk (karena ada di `must`)

#### `term type_product_id` (dalam `should`)
- Produk dengan kategori yang sama mendapat **bonus skor** (boost 2.0x)
- Ini tidak menjadi syarat wajib — produk beda kategori tapi sangat mirip deskripsinya tetap bisa muncul
- Di sinilah "rekomendasi cerdas" bekerja: preferensikan kategori sama, tapi tidak eksklusif

#### `ids must_not`
- Mengecualikan produk itu sendiri dari hasil — tidak ada gunanya merekomendasikan produk yang sedang dilihat

---

## 8. Alur Request Lengkap

### Skenario: User minta rekomendasi untuk Produk ID 42

```
1. Client: GET /api/v1/products/42/recommendations?limit=5

2. Handler (handler_recommendation.go)
   - Parse path param :id → 42
   - Parse query param limit → 5
   - Panggil usecase.Execute({ProductID: 42, Limit: 5})

3. Use Case (productrecommendation/interactor.go)
   - outport.GetProductByID(ctx, 42)
       → Redis cache hit? Return dari cache
       → Miss? SELECT * FROM products JOIN type_products WHERE p.id = 42
   - Dapat product: {Id:42, TypeProductID:3, Name:"Sepatu Lari..."}
   - outport.SearchSimilarProducts(ctx, 42, 3, 5)

4. Gateway (impl_elasticsearch.go)
   - Bangun MLT query dengan productID=42, typeProductID=3, size=5
   - POST /{esIndex}/_search (query JSON)
   - Elasticsearch proses:
       a. Fetch dokumen ID "42" dari index
       b. Ekstrak term signifikan dari field name, description
       c. Cari dokumen lain yang mirip
       d. Boost dokumen dengan type_product_id=3
       e. Exclude dokumen ID "42"
       f. Return top 5 hasil
   - Parse response JSON → []entity.Product

5. Use Case
   - Map entity.Product → []RecommendationItem
   - Return InportResponse{ProductID: 42, Recommendations: [...5 produk...]}

6. Handler
   - ResponseOKWithMessage(c, "Success", res)

7. Client menerima:
{
  "status": 200,
  "message": "Success",
  "data": {
    "product_id": 42,
    "recommendations": [
      {"id": 15, "name": "Sepatu Jogging Adidas", "price": 450000, ...},
      {"id": 8,  "name": "Sepatu Running Asics",  "price": 380000, ...},
      ...
    ]
  }
}
```

---

## 9. API Endpoint

### GET `/api/v1/products/:id/recommendations`

Mendapatkan rekomendasi produk serupa berdasarkan Elasticsearch MLT.

**Parameters:**

| Parameter | Lokasi | Tipe   | Default | Keterangan                    |
|-----------|--------|--------|---------|-------------------------------|
| `id`      | path   | int64  | -       | ID produk sumber              |
| `limit`   | query  | int    | 5       | Jumlah rekomendasi (max: 10)  |

**Response sukses (200):**
```json
{
  "status": 200,
  "message": "Success",
  "data": {
    "product_id": 42,
    "recommendations": [
      {
        "id": 15,
        "sku": "SKU-015",
        "name": "Sepatu Jogging Adidas",
        "type_product_id": 3,
        "type_product_name": "Sepatu",
        "description": "Sepatu jogging ringan untuk olahraga harian",
        "unit": "pcs",
        "stock": 20,
        "price": 450000
      }
    ]
  }
}
```

**Response error (404):** Produk sumber tidak ditemukan di MySQL.

**Response kosong:** Jika ES tidak tersedia atau belum ada produk yang diindeks, `recommendations` akan berupa array kosong `[]`.

> **Catatan:** Produk hanya masuk ke index ES saat dibuat/diupdate **setelah** fitur ini aktif. Produk yang sudah ada di MySQL sebelum ES dijalankan tidak otomatis terindeks — perlu re-index manual (lihat seksi 11).

---

## 10. Standar Industri — Apa yang Dilakukan Sistem Production?

Implementasi ini adalah **foundational pattern** yang benar. Berikut perbedaan dengan sistem production skala besar:

### 1. Async Indexing via Message Queue

**Implementasi ini:** Synchronous dual-write (tulis MySQL → langsung kirim ke ES di request yang sama)

**Production:** Gunakan message queue (Kafka, RabbitMQ) untuk async indexing:

```
MySQL write → publish event ke Kafka topic "product.updated"
                    ↓ (consumer terpisah, async)
              Consumer baca event → index ke ES
```

**Kenapa lebih baik?**
- Request lebih cepat (tidak nunggu ES)
- Retry otomatis jika ES down
- Scalable — bisa banyak consumer secara paralel
- Eventual consistency (ES akan eventual up-to-date)

### 2. Initial Data Seeding / Re-indexing

**Implementasi ini:** Tidak ada — produk lama tidak otomatis terindeks.

**Production:** Punya pipeline re-index:
- Ambil semua produk dari MySQL (dalam batch)
- Bulk index ke ES menggunakan `_bulk` API
- Biasanya dijalankan via script atau background job

```bash
# Contoh konsep re-indexing via bulk API
POST /products/_bulk
{"index": {"_id": "1"}}
{"id": 1, "name": "...", ...}
{"index": {"_id": "2"}}
{"id": 2, "name": "...", ...}
```

### 3. Collaborative Filtering (Rekomendasi berbasis perilaku user)

**Implementasi ini:** Content-based filtering murni (kemiripan teks).

**Production (e-commerce besar):** Hybrid approach:
- Content-based (seperti implementasi ini) — "produk serupa secara deskripsi"
- Collaborative filtering — "user yang melihat produk ini juga melihat..."
- Behavioral signals — click-through rate, purchase history, dwell time

Sistem seperti Amazon, Tokopedia menggunakan machine learning models (matrix factorization, neural collaborative filtering) yang berjalan di atas data interaksi user yang dikumpulkan di data warehouse.

### 4. Relevance Tuning

**Implementasi ini:** Default MLT parameters.

**Production:** A/B testing untuk tuning parameter:
- `min_term_freq`, `min_doc_freq`, `max_query_terms` dioptimalkan via eksperimen
- Custom analyzer (stopwords bahasa Indonesia, stemmer Bahasa)
- Field-specific boost tuning berdasarkan CTR data

### 5. Dedicated Search Service

**Implementasi ini:** Search logic ada di dalam gateway (monolith).

**Production (microservices):** Search service terpisah:
```
Product Service → publish event
Search Service  ← konsumsi event, kelola ES index
API Gateway     → route /recommendations ke Search Service
```

### 6. Caching Hasil Rekomendasi

**Implementasi ini:** Tidak ada caching untuk hasil ES.

**Production:** Cache hasil rekomendasi di Redis dengan TTL pendek (5-10 menit):
- Key: `rec:product:{id}:limit:{n}`
- Rekomendasi tidak perlu real-time — slight staleness acceptable

---

## 11. Keterbatasan Implementasi Ini

1. **Produk lama tidak terindeks** — hanya produk yang dibuat/diupdate setelah ES aktif yang masuk index. Solusi: buat script re-index yang memanggil `SaveProduct` ulang untuk semua produk, atau langsung bulk index via ES API.

2. **Tidak ada caching rekomendasi** — setiap request memukul ES langsung. Solusi: tambahkan Redis cache dengan key `rec:product:{id}`.

3. **Bahasa Indonesia tidak dioptimalkan** — analyzer `standard` bekerja dengan tokenisasi spasi, tapi tidak memahami stemming Bahasa Indonesia (misal: "berlari" dan "lari" dianggap berbeda). Solusi: gunakan plugin ES `analysis-icu` dengan custom analyzer untuk Bahasa Indonesia.

4. **Single-node ES** — konfigurasi `discovery.type=single-node` tidak cocok untuk production. Production pakai minimum 3 node untuk high availability.

5. **No security on ES** — `xpack.security.enabled=false` hanya untuk development. Production harus enable security + TLS.
