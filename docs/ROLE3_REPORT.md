# Role 3 — Binary Format and Reader

Role 3 provides the binary file format, sequential binary reader, and CSV-to-binary converter. The reader implements the shared `Reader` contract, exposes column names and types through `Schema()`, and returns one `schema.Row` at a time.

Version 1 stores an eight-byte magic identifier, version, column count, record count, column metadata, fixed-size records, and a CRC32 integrity value. It supports Int (signed 64-bit), Float (float64), and String (256-byte field plus length). Values are represented as Int (`Type`, `I`, `S`), Float (`Type`, `F`, `S`), and String (`S`) as appropriate.

The reader validates the header and file size, then streams records. At end of file, it verifies CRC32 and reports checksum mismatch instead of returning EOF. The converter uses `reader.NewCSV`, infers types from the CSV reader's `Value.S` text, and serializes using `encoding/binary` and CRC32.

Tests cover round-trip behavior, truncation at every file length, bit flips, invalid magic/header, and invalid size.
