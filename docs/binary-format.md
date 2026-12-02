# Binary Format Specification (Version 1)

## 3. Header
The file starts with an 8-byte magic identifier `RQBIN001`, a 2-byte version (1), a 2-byte column count (1–256), and an 8-byte record count. All numeric header values are little-endian.

## 4. Column metadata and types
Each column metadata entry contains a 2-byte name length, a 1-byte type code, and the UTF-8 column name. Type codes: 1 = signed int64, 2 = float64, 3 = string. Names are stored in schema order.

## 5. Fixed-size records
Int and Float values use 8 bytes each. String values are encoded as a 2-byte byte-length followed by a 256-byte storage area. Each record has a fixed width calculated from its column types. Strings are limited to 256 bytes.

## 6. Integrity and validation
A 4-byte IEEE CRC32 checksum is appended after all records, covering the preceding file bytes. The reader validates magic, version, column count and types, metadata, and declared file size before reading records. It reads rows sequentially, returns `io.EOF` only after verifying the checksum, and returns an error on checksum mismatch.
