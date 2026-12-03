# XLSX reader fixtures (ADR-0028 decision 5)

Every `*.xlsx` here holds the **same table** on its first sheet, so `TestProducers_ADR0028`
expects one result for all of them:

| Row | A Tanggal | B Nama barang | C Jumlah | D Satuan | E Harga | F Total | G Toko | H Lunas |
| --- | --------- | ------------- | -------- | -------- | ------- | ------- | ------ | ------- |
| 1 | Tanggal | Nama barang | Jumlah | Satuan | Harga | Total | Toko | Lunas |
| 2 | 30/11/2026 (date cell) | Beras | 5 | kg | 15000 | `=C2*E2` (75000) | Toko Ani | TRUE |
| 3 | 01/12/2026 (date cell) | Telur | 1,5 | kg | 28000 | `=C3*E3` (42000) | (empty) | FALSE |
| 4 | `02/12/2026` (text) | **Minyak** goreng (rich text) | 2 | liter | 18500 | `=C4*E4` (37000) | Toko Ani | (empty) |
| 5 | (empty row) | | | | | | | |
| 6 | 03/12/2026 (date cell) | Sabun | 1 | pcs | 4500 | `=NA()` (#N/A) | | |

| File | Producer habits it carries |
| ---- | -------------------------- |
| `excel.xlsx` | Microsoft 365: markup-compatibility namespaces, `spans`/`dyDescent` on rows, a styled empty cell, theme and docProps parts, a phonetic run (`rPh`) in a shared string |
| `excel-mac-1904.xlsx` | as above with `date1904="1"` (date serials 1462 lower) |
| `libreoffice.xlsx` | LibreOffice Calc: absolute relationship targets (`/xl/...`), `t="n"` on numbers, `<f aca="false">`, `date1904="false"` |
| `google-sheets.xlsx` | Google Sheets: cached formula numbers written as `75000.0`, a second sheet **Rekap** with a text formula (`t="str"`) and an external hyperlink relationship |

These files are **reconstructions** written by `gen/main.go` from the producers' known
part layouts (`go run ./internal/modules/capture/internal/adapters/xlsx/testdata/gen`
from `services/api`); no Excel, LibreOffice or Google Sheets was available when M8.1 was
built. To use a real export instead, build the table above in that program, save it as
XLSX (first sheet named as in the test, Google Sheets with a second sheet `Rekap`: A1
`Total`, B1 `="Rp"&SUM(Belanja!F2:F4)`), and replace the file: the test must still pass.
