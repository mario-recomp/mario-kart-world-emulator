# Eglantine-MKW (`1.8.1`)

Title-tuned compatibility profile built on **Takoroka's `eden-nx2`** branch for **Mario Kart World** (`0400C3F00006E000`), focusing on 8 GB VRAM ceilings, atomic shader-cache durability, and clean AMD Radeon shutdowns.

<table>
  <tr>
  <img width="640" height="480" alt="images1" src="https://github.com/user-attachments/assets/68969227-1f6a-456b-bd8c-88315a474edc" />
<img width="1920" height="1080" alt="images2" src="https://github.com/user-attachments/assets/3ceba5d6-7d8d-4de1-9ae8-0c0551ea038e" />

<img width="1280" height="720" alt="images3" src="https://github.com/user-attachments/assets/0ed09fd8-45eb-4566-a6eb-a459f6983c6c" />

## Release `1.8.1` Engineering Notes

- [x] **8 GB GPU VRAM Envelope** — Automatic `BC3` ASTC texture recompression plus driver-budget limits keep 8 GB cards around `~6.6 GB` peak VRAM; 12 GB+ GPUs retain native ASTC with `FIFO Relaxed` presentation.
- [x] **Atomic Shader Cache Commits** — Writes pipeline updates to temporary files before atomic rename, eliminating corrupted disk caches after hard exits.
- [x] **Radeon Shutdown & Leak Fixes** — Closes shader-compilation heap leaks and prevents driver hangs on AMD Radeon window exit.

<p align="center">
<img width="956" height="526" alt="images4" src="https://github.com/user-attachments/assets/df661cbd-d403-4757-891a-0b91b25ca927" />

<img width="1920" height="1080" alt="images5" src="https://github.com/user-attachments/assets/43369606-9670-456b-a53e-72eb7160623f" />
<img width="1280" height="720" alt="images6" src="https://github.com/user-attachments/assets/89a94e9b-7bf1-445d-a1b6-8fa8d29c4297" />

## Update `917504` Mount & VRAM Estimator (Go)

Copy your own legally dumped `prod.keys` into `%APPDATA%\eden\keys\`, then open `updates\917504\exefs\main` via **File → Load File**. Check recommended ASTC mode for your GPU memory using the Go CLI (`configs/astc_bc3.ini`):

```bash
go run ./cmd/vram-budget -vram 8
```

<table>
  <tr>
<img width="1080" height="633" alt="images7" src="https://github.com/user-attachments/assets/ab5efe0f-b64c-4cc6-a98a-c17d6e960bc5" />
<img width="640" height="377" alt="images8" src="https://github.com/user-attachments/assets/aeb8cefe-c298-42fe-8810-bcc1d5ea3dfc" />

</table>
