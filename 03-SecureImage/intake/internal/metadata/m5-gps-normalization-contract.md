# M5: GPS Normalization Contract

Dokumen ini menetapkan kontrak input dan expected output untuk `normalizeGPS()` pada package `metadata` SecureImage.

**Scope:** normalisasi GPS dari sumber EXIF, meliputi validasi Rational, koordinat Latitude/Longitude, reference N/S/E/W, Positioning Error, dan Map Datum. Dokumen ini tidak mencakup ekstraksi metadata melalui dependency, XMP, C2PA, geofencing, reverse geocoding, atau keputusan bisnis.

## 1. Input contract

Bentuk input yang digunakan:

```go
type EXIFGPSRaw struct {
    Latitude         *Rational
    LatitudeRef      *string
    Longitude        *Rational
    LongitudeRef     *string
    PositioningError *Rational
    MapDatum         *string
}
```

`Rational` menyimpan numerator, denominator, dan rasio numerik yang telah dihitung oleh adapter:

```go
type Rational struct {
    Numerator   uint32
    Denominator uint32
    Ratio       float64
}
```

Notasi pada tabel:

- `R(n, d, q)` = Rational dengan numerator `n`, denominator `d`, dan `Ratio` `q`.
- `V(x)` = pointer ke nilai `float64`.
- `S(x)` = pointer ke string.
- `nil` = tag tidak ditemukan.
- `NaN` dan `Inf` adalah nilai floating-point khusus.
- Kecuali disebutkan lain, `PositioningError` dan `MapDatum` tidak tersedia.

## 2. State contract

`GPSObservation.State` menggambarkan status pasangan koordinat, bukan status seluruh metadata GPS.

| State | Kondisi |
|---|---|
| `FieldAbsent` | Latitude dan Longitude tidak menghasilkan koordinat yang dapat digunakan, dan tidak ada komponen koordinat invalid yang ditemukan. |
| `FieldPartial` | Tepat satu koordinat lengkap dan valid; koordinat pasangannya tidak ditemukan. |
| `FieldPresent` | Latitude dan Longitude lengkap serta valid. |
| `FieldInvalid` | Ada nilai koordinat atau reference yang ditemukan tetapi invalid/tidak lengkap secara struktural. |
| `FieldSkipped` | GPS sengaja tidak diperiksa karena Options. Ini ditentukan di luar `normalizeGPS()`. |

Aturan prioritas:

1. Jika ada komponen koordinat yang ditemukan tetapi invalid, state menjadi `FieldInvalid`.
2. Jika tidak ada komponen invalid dan kedua koordinat valid, state menjadi `FieldPresent`.
3. Jika tidak ada komponen invalid dan hanya satu koordinat valid, state menjadi `FieldPartial`.
4. Jika tidak ada koordinat yang valid dan tidak ada komponen koordinat invalid, state menjadi `FieldAbsent`.

Koordinat yang valid tetap dipertahankan meskipun koordinat pasangannya invalid. Field yang invalid tidak menghasilkan nilai koordinat.

## 3. Rational validation

Sebelum koordinat diproses oleh `validateDMS()`, Rational harus lolos `validateRational()`.

| Kondisi | Hasil validasi | Finding code |
|---|---|---|
| Numerator `0`, denominator `1`, ratio `0` | Valid | Tidak ada |
| Numerator positif, denominator positif, ratio finite | Valid | Tidak ada |
| Denominator `0` | Invalid | `GPS_LATITUDE_DENOMINATOR_ZERO` atau `GPS_LONGITUDE_DENOMINATOR_ZERO` |
| Ratio `NaN` atau `Inf` | Invalid | `GPS_LATITUDE_RATIONAL_NON_FINITE` atau `GPS_LONGITUDE_RATIONAL_NON_FINITE` |
| Error Rational lain yang tidak dikenali | Invalid | `GPS_LATITUDE_RATIONAL_INVALID` atau `GPS_LONGITUDE_RATIONAL_INVALID` |

Numerator nol adalah nilai yang valid. Denominator nol selalu invalid. Validitas rentang geografis diperiksa setelah Rational validation.

## 4. Coordinate and reference rules

### Latitude

- Reference yang diterima: `N` dan `S`.
- Batas nilai sebelum tanda diterapkan: `0` sampai `90`, inklusif.
- `N` menghasilkan nilai positif.
- `S` menghasilkan nilai negatif.

### Longitude

- Reference yang diterima: `E` dan `W`.
- Batas nilai sebelum tanda diterapkan: `0` sampai `180`, inklusif.
- `E` menghasilkan nilai positif.
- `W` menghasilkan nilai negatif.

Nilai `NaN`, `+Inf`, `-Inf`, dan nilai negatif sebelum reference diterapkan adalah invalid. Reference kosong atau di luar himpunan yang diterima adalah invalid.

| Kondisi | Finding code |
|---|---|
| Latitude reference tidak tersedia sementara Latitude tersedia | `GPS_LATITUDE_REFERENCE_MISSING` |
| Latitude reference bukan `N` atau `S` | `GPS_LATITUDE_REFERENCE_INVALID` |
| Longitude reference tidak tersedia sementara Longitude tersedia | `GPS_LONGITUDE_REFERENCE_MISSING` |
| Longitude reference bukan `E` atau `W` | `GPS_LONGITUDE_REFERENCE_INVALID` |
| Latitude di luar rentang atau bukan finite | `GPS_LATITUDE_COORDINATE_INVALID` |
| Longitude di luar rentang atau bukan finite | `GPS_LONGITUDE_COORDINATE_INVALID` |
| Reference tersedia tetapi nilai koordinat tidak tersedia | `GPS_LATITUDE_VALUE_MISSING` atau `GPS_LONGITUDE_VALUE_MISSING` |

`0`, `90`, dan `180` valid pada posisi batas yang sesuai. Nilai `90.00001` untuk Latitude dan `180.00001` untuk Longitude invalid.

## 5. Expected cases: User POV

Kasus normal dan data yang tidak tersedia.

| ID | Input | Expected `GPSObservation` | Expected findings |
|---|---|---|---|
| U1 | Semua field `nil` | `State=FieldAbsent`; Latitude/Longitude `nil` | `[]` |
| U2 | Latitude `R(62,10,6.2)`, ref `S`; Longitude `R(1068,10,106.8)`, ref `E` | `FieldPresent`; Latitude `-6.2`; Longitude `106.8` | `[]` |
| U3 | Latitude `R(62,10,6.2)`, ref `N`; Longitude `R(1068,10,106.8)`, ref `W` | `FieldPresent`; Latitude `6.2`; Longitude `-106.8` | `[]` |
| U4 | Latitude `R(0,1,0)`, ref `N`; Longitude `R(0,1,0)`, ref `E` | `FieldPresent`; Latitude `0`; Longitude `0` | `[]` |
| U5 | Latitude `R(90,1,90)`, ref `N`; Longitude `R(180,1,180)`, ref `E` | `FieldPresent`; Latitude `90`; Longitude `180` | `[]` |
| U6 | Latitude `R(8999999,100000,89.99999)`, ref `N`; Longitude `R(17999999,100000,179.99999)`, ref `E` | `FieldPresent`; kedua nilai dipertahankan | `[]` |
| U7 | Latitude dan ref valid; Longitude dan ref `nil` | `FieldPartial`; Latitude tersedia; Longitude `nil` | `[]` |
| U8 | Longitude dan ref valid; Latitude dan ref `nil` | `FieldPartial`; Latitude `nil`; Longitude tersedia | `[]` |
| U9 | Koordinat dan reference `nil`; hanya MapDatum tersedia | `FieldAbsent`; koordinat `nil`; MapDatum dipertahankan | `[]` |
| U10 | Koordinat dan reference `nil`; hanya PositioningError valid | `FieldAbsent`; koordinat `nil`; PositioningError dipertahankan | `[]` |
| U11 | Kedua koordinat valid; PositioningError `nil` | `FieldPresent`; PositioningError `nil` | `[]` |
| U12 | Kedua koordinat valid; MapDatum `nil` | `FieldPresent`; MapDatum `nil` | `[]` |
| U13 | Kedua koordinat valid; MapDatum `" WGS-84 "` | `FieldPresent`; MapDatum `"WGS-84"` setelah trim | `[]` |
| U14 | Kedua koordinat valid; MapDatum `"UNKNOWN-DATUM"` | `FieldPresent`; MapDatum dipertahankan | `[]` |
| U15 | Kedua koordinat valid; MapDatum kosong/whitespace | `FieldPresent`; MapDatum `nil` | `[]` |

Pada U7 dan U8, koordinat yang tersedia harus memiliki reference yang valid. Jika reference-nya hilang, kasus tersebut masuk ke POV Audit sebagai input tidak lengkap.

## 6. Expected cases: Attacker POV

Kasus Rational, reference, dan koordinat invalid. Koordinat pasangan yang tidak disebutkan diasumsikan valid.

| ID | Input | Expected `GPSObservation` | Expected findings |
|---|---|---|---|
| A1 | Latitude `R(12,0,NaN)`; Longitude valid | `FieldInvalid`; Latitude `nil`; Longitude dipertahankan | `GPS_LATITUDE_DENOMINATOR_ZERO` |
| A2 | Latitude valid; Longitude `R(12,0,NaN)` | `FieldInvalid`; Latitude dipertahankan; Longitude `nil` | `GPS_LONGITUDE_DENOMINATOR_ZERO` |
| A3 | Latitude `R(12,1,NaN)`; Longitude valid | `FieldInvalid`; Latitude `nil`; Longitude dipertahankan | `GPS_LATITUDE_RATIONAL_NON_FINITE` |
| A4 | Latitude valid; Longitude `R(12,1,+Inf)` | `FieldInvalid`; Latitude dipertahankan; Longitude `nil` | `GPS_LONGITUDE_RATIONAL_NON_FINITE` |
| A5 | Kedua Rational invalid | `FieldInvalid`; kedua koordinat `nil` | Dua Rational findings yang sesuai |
| A6 | Latitude `-6.2`, ref `S` | `FieldInvalid`; Latitude `nil` | `GPS_LATITUDE_COORDINATE_INVALID` |
| A7 | Longitude `-106.8`, ref `W` | `FieldInvalid`; Longitude `nil` | `GPS_LONGITUDE_COORDINATE_INVALID` |
| A8 | Latitude `90.00001`, ref `N` | `FieldInvalid`; Latitude `nil` | `GPS_LATITUDE_COORDINATE_INVALID` |
| A9 | Longitude `180.00001`, ref `E` | `FieldInvalid`; Longitude `nil` | `GPS_LONGITUDE_COORDINATE_INVALID` |
| A10 | Latitude valid, ref `X` | `FieldInvalid`; Latitude `nil` | `GPS_LATITUDE_REFERENCE_INVALID` |
| A11 | Longitude valid, ref `X` | `FieldInvalid`; Longitude `nil` | `GPS_LONGITUDE_REFERENCE_INVALID` |
| A12 | Latitude tersedia, LatitudeRef `nil` | `FieldInvalid`; Latitude `nil` | `GPS_LATITUDE_REFERENCE_MISSING` |
| A13 | Longitude tersedia, LongitudeRef `nil` | `FieldInvalid`; Longitude `nil` | `GPS_LONGITUDE_REFERENCE_MISSING` |
| A14 | Latitude `nil`, LatitudeRef `N` | `FieldInvalid`; Latitude `nil` | `GPS_LATITUDE_VALUE_MISSING` |
| A15 | Longitude `nil`, LongitudeRef `E` | `FieldInvalid`; Longitude `nil` | `GPS_LONGITUDE_VALUE_MISSING` |
| A16 | Latitude dan Longitude keduanya invalid | `FieldInvalid`; kedua koordinat `nil` | Dua findings sesuai penyebab masing-masing |
| A17 | Latitude invalid; Longitude dan reference `nil` | `FieldInvalid`; kedua koordinat `nil` | Latitude finding saja |
| A18 | Latitude dan reference `nil`; Longitude invalid | `FieldInvalid`; kedua koordinat `nil` | Longitude finding saja |

## 7. Expected cases: Audit POV — Positioning Error

Latitude dan Longitude diasumsikan valid pada seluruh kasus berikut.

| ID | PositioningError | Expected `GPSObservation` | Expected findings |
|---|---|---|---|
| T1 | `nil` | `FieldPresent`; PositioningError `nil` | `[]` |
| T2 | `R(0,1,0)` | `FieldPresent`; PositioningError `0` | `[]` |
| T3 | `R(12,1,12)` | `FieldPresent`; PositioningError `12` | `[]` |
| T4 | `R(1,2,0.5)` | `FieldPresent`; PositioningError `0.5` | `[]` |
| T5 | `R(12,0,NaN)` | `FieldPresent`; PositioningError `nil` | `GPS_POSITIONING_ERROR_DENOMINATOR_ZERO` |
| T6 | `R(12,1,NaN)` | `FieldPresent`; PositioningError `nil` | `GPS_POSITIONING_ERROR_NON_FINITE` |
| T7 | `R(12,1,+Inf)` | `FieldPresent`; PositioningError `nil` | `GPS_POSITIONING_ERROR_NON_FINITE` |
| T8 | Ratio negatif | `FieldPresent`; PositioningError `nil` | `GPS_POSITIONING_ERROR_INVALID` |
| T9 | Nilai sangat besar tetapi finite dan lolos validasi Rational | `FieldPresent`; nilai dipertahankan | `[]` |

Positioning Error invalid tidak mengubah state koordinat yang valid. Nilai error yang invalid tidak dimasukkan ke `PositioningErrorMeters`.

## 8. Findings contract

Semua finding dari kasus di atas menggunakan:

```text
Severity: WARNING
Sources: [EXIF]
```

Daftar code:

| Code | Field |
|---|---|
| `GPS_LATITUDE_RATIONAL_INVALID` | `GPS_LATITUDE` |
| `GPS_LATITUDE_DENOMINATOR_ZERO` | `GPS_LATITUDE` |
| `GPS_LATITUDE_RATIONAL_NON_FINITE` | `GPS_LATITUDE` |
| `GPS_LONGITUDE_RATIONAL_INVALID` | `GPS_LONGITUDE` |
| `GPS_LONGITUDE_DENOMINATOR_ZERO` | `GPS_LONGITUDE` |
| `GPS_LONGITUDE_RATIONAL_NON_FINITE` | `GPS_LONGITUDE` |
| `GPS_LATITUDE_COORDINATE_INVALID` | `GPS_LATITUDE` |
| `GPS_LONGITUDE_COORDINATE_INVALID` | `GPS_LONGITUDE` |
| `GPS_LATITUDE_REFERENCE_MISSING` | `GPS_LATITUDE_REF` |
| `GPS_LONGITUDE_REFERENCE_MISSING` | `GPS_LONGITUDE_REF` |
| `GPS_LATITUDE_REFERENCE_INVALID` | `GPS_LATITUDE_REF` |
| `GPS_LONGITUDE_REFERENCE_INVALID` | `GPS_LONGITUDE_REF` |
| `GPS_LATITUDE_VALUE_MISSING` | `GPS_LATITUDE` |
| `GPS_LONGITUDE_VALUE_MISSING` | `GPS_LONGITUDE` |
| `GPS_POSITIONING_ERROR_DENOMINATOR_ZERO` | `GPS_POSITIONING_ERROR` |
| `GPS_POSITIONING_ERROR_NON_FINITE` | `GPS_POSITIONING_ERROR` |
| `GPS_POSITIONING_ERROR_INVALID` | `GPS_POSITIONING_ERROR` |

`Message` menjelaskan penyebab spesifik. Kode finding menjadi identitas stabil yang dapat digunakan main project; main project tidak perlu melakukan parsing terhadap teks `Message`.

## 9. Fallback rules

| Kondisi | Fallback |
|---|---|
| Rational denominator nol | Koordinat terkait `nil`; finding denominator zero |
| Rational menghasilkan NaN/Inf | Koordinat terkait `nil`; finding non-finite |
| Error Rational tidak dikenali | Koordinat terkait `nil`; finding Rational invalid generik |
| Reference tidak dikenal | Koordinat terkait `nil`; finding reference invalid |
| Reference tidak tersedia sementara koordinat tersedia | Koordinat terkait `nil`; finding reference missing |
| Reference tersedia tetapi koordinat tidak tersedia | Finding value missing |
| Koordinat melewati rentang geografis | Koordinat terkait `nil`; finding coordinate invalid |
| Satu koordinat invalid dan pasangannya valid | Pertahankan koordinat valid; state `FieldInvalid` |
| Positioning Error invalid | Buang hanya Positioning Error; pertahankan state koordinat |
| MapDatum kosong/whitespace | Simpan sebagai `nil`; tanpa finding |
| MapDatum tidak dikenal | Pertahankan nilai; tanpa finding |
| Field tidak ditemukan | Representasikan sebagai `nil`; tanpa finding, kecuali reference tersedia tanpa nilai koordinat |
| Seluruh input GPS tidak ditemukan | `FieldAbsent`, tanpa finding |
| GPS dilewati oleh Options | `FieldSkipped` di luar `normalizeGPS()` |

## 10. Batas tanggung jawab `normalizeGPS()`

`normalizeGPS()` hanya:

1. Memeriksa keberadaan data GPS.
2. Memvalidasi Rational Latitude dan Longitude.
3. Memvalidasi reference N/S/E/W.
4. Memvalidasi rentang koordinat.
5. Menerapkan tanda positif/negatif berdasarkan reference.
6. Memvalidasi Positioning Error.
7. Mempertahankan Map Datum.
8. Menghasilkan `GPSObservation` dan `MetadataFinding`.

`normalizeGPS()` tidak:

- Melakukan ekstraksi binary atau parsing EXIF.
- Menghitung jarak atau geofence.
- Memverifikasi keaslian lokasi.
- Menentukan apakah gambar diterima atau ditolak oleh main project.
- Mengubah `FieldSkipped` berdasarkan Options.
