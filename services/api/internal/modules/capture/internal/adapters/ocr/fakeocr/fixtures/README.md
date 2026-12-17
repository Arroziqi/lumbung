# Fake OCR fixtures (ADR-0035)

Each `<name>.txt` is what `ocr-struk` (RapidOCR) returned for a sample image, line by
line, with the sample's own quirks kept (labels and values on separate lines, lost
spaces). A test or E2E upload named `<name>.png` (any image) reads that text when
`OCR_FAKE=true`. Use made-up stores, names and numbers only.
