# Binario Pre-compilato (Windows)

## ⚠️ Windows Only

Questo tool funziona **esclusivamente su Windows** per motivi tecnici fondamentali.

## 📁 File Disponibile

```
bin/
└── windows/
    └── rfcrack.exe      # Windows x86 (2.73 MB)
```

## 🔴 Perché Solo Windows?

### 1. RSPlay.dll - Dipendenza Critica
Il tool dipende da `RSPlay.dll`, una libreria nativa **Windows-only** fornita con:
- **VideoPlayer** software di Raysharp
- Installato in: `C:\Program Files (x86)\VIDEO PLAYER\VideoPlayer\`

### 2. Architettura x86 Obbligatoria
- `RSPlay.dll` è una DLL a **32-bit (x86)**
- Richiede compilazione x86 per compatibilità
- Non esistono versioni Linux/macOS di questa libreria

### 3. API Windows Specifiche
- GUI usa `comdlg32.dll` e `user32.dll`
- `VirtualAlloc` con permessi esecuzione
- Calling convention Windows-specifiche

## 🚀 Utilizzo

### Requisiti
- Windows 10/11 (32/64 bit)
- **VideoPlayer** installato (fornito da Raysharp)

### Download ed Esecuzione
```cmd
# Scarica: bin/windows/rfcrack.exe
# Scarica: dvr_passwords.txt

# Help
rfcrack.exe --help

# CLI
rfcrack.exe video.rf passwords.txt

# GUI
rfcrack.exe
```

## 🔧 Compilazione

```bash
# Solo Windows x86 funzionale
set GOOS=windows
set GOARCH=386
set CGO_ENABLED=0
go build -o rfcrack.exe rfcrack.go
```

## 🐛 Troubleshooting

### "Impossibile caricare RSPlay.dll"
**Causa**: VideoPlayer non installato
**Soluzione**: Installa VideoPlayer dal sito Raysharp

### "VirtualAlloc fallito"  
**Causa**: Permessi insufficienti
**Soluzione**: Esegui come amministratore

### Performance lente
**Causa**: Antivirus bloccante
**Soluzione**: Aggiungi eccezione per rfcrack.exe

## 📋 Note Tecniche

- **Piattaforma**: Windows only
- **Architettura**: x86 (32-bit)
- **Dipendenza**: RSPlay.dll (Raysharp)
- **GUI**: Windows API native
- **Linguaggio**: Go con shellcode x86

## ⚠️ Avvertenze Importanti

1. **Non funzionerà** su Linux, macOS, o altri OS
2. **Richiede obbligatoriamente** installazione VideoPlayer
3. **Non è portabile** per motivi di dipendenze native
4. **Shellcode x86** è specifico per Windows

Questo è un tool **specializzato** che sfrutta componenti nativi del produttore Raysharp.
