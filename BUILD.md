# Compilazione e Utilizzo

## Compilazione

### Prerequisiti
- Windows 10/11 (32/64 bit)
- Go 1.26 o superiore
- VideoPlayer installato (fornito da Raysharp)

### Passaggi di Compilazione

1. **Apri Prompt dei Comandi o PowerShell**

2. **Imposta architettura x86** (obbligatorio):
   ```cmd
   set GOARCH=386
   set CGO_ENABLED=0
   ```

3. **Compila il programma**:
   ```cmd
   go build -o rfcrack.exe rfcrack.go
   ```

4. **Verifica compilazione**:
   ```cmd
   rfcrack.exe --help
   ```

ℹ️ **Nota**: La compilazione x86 è obbligatoria perché `RSPlay.dll` è una DLL a 32 bit.

## Utilizzo

### Modalità CLI (Consigliata per automazione)

```cmd
# Uso base con wordlist personalizzata
rfcrack.exe video.rf passwords.txt

# Uso con password DVR comuni incluse
rfcrack.exe video.rf dvr_passwords.txt

# Visualizza aiuto
rfcrack.exe --help
```

### Modalità GUI (User-friendly)

```cmd
# Avvia interfaccia grafica
rfcrack.exe
```

La GUI mostrerà due finestre di dialogo:
1. **Selezione file video** - Scegli il file `.rf` cifrato
2. **Selezione wordlist** - Scegli il file con le password

## Esempi Pratici

### Scenario 1: Password dimenticata
```cmd
# Hai un file export.rf ma non ricordi la password
rfcrack.exe export.rf dvr_passwords.txt
```

### Scenario 2: Script automatizzato
```cmd
# Batch per testare più file
for %%f in (*.rf) do (
    echo Testando: %%f
    rfcrack.exe "%%f" dvr_passwords.txt
)
```

### Scenario 3: Password personalizzata
```cmd
# Hai una lista di password candidate in my_passwords.txt
rfcrack.exe video.rf my_passwords.txt
```

## Output del Programma

### Durante l'attacco
```
╔══════════════════════════════════════════════════════╗
║              RF CRACK - Attacco in corso            ║
╚══════════════════════════════════════════════════════╝
  File video:  export.rf
  Password:    50 candidati
  Codici: -7=sbagliata  0=TROVATA!
──────────────────────────────────────────────────────────

[*] Fase 1: Wordlist (50 password)
  [50/50] 2850.2 pwd/s
```

### Quando trova la password
```
  ██████████████████████████████████████████████████
  ██  PASSWORD TROVATA: [password]               ██
  ██  Tentativi: 42       Tempo: 0.014s           ██
  ██████████████████████████████████████████████████
```

## Risoluzione Problemi

### Errore: "Impossibile caricare RSPlay.dll"
**Causa**: VideoPlayer non installato o percorso errato.
**Soluzione**: 
1. Installa VideoPlayer dal sito Raysharp
2. Verifica installazione in `C:\Program Files (x86)\VIDEO PLAYER\VideoPlayer\`

### Errore: "VirtualAlloc fallito"
**Causa**: Permessi insufficienti o antivirus bloccante.
**Soluzione**:
1. Esegui come amministratore
2. Aggiungi eccezione antivirus per rfcrack.exe

### Performance lente
**Causa**: Antivirus in tempo reale.
**Soluzione**: Disabilita temporaneamente l'antivirus durante l'esecuzione.

## File di Output

Il programma non crea file di output temporanei. 
Tutta l'elaborazione avviene in memoria e il risultato viene mostrato a schermo.

## Log e Debug

Per debug avanzato, reindirizza l'output:
```cmd
rfcrack.exe video.rf passwords.txt > log.txt 2>&1
```

## Integrazione con altri strumenti

### PowerShell
```powershell
# Script PowerShell per processare directory
Get-ChildItem *.rf | ForEach-Object {
    Write-Host "Testing: $($_.Name)"
    .\rfcrack.exe $_.FullName dvr_passwords.txt
}
```

### Batch file
```cmd
@echo off
echo RF Password Recovery Tool
echo.
set /p filename="Inserisci nome file .rf: "
rfcrack.exe %filename% dvr_passwords.txt
pause
```

## Performance Attese

| Tipo di Attacco | Password/Secondo | Tempo Stimato |
|----------------|------------------|---------------|
| Wordlist (50)  | ~3000            | <1 secondo    |
| PIN 4 cifre    | ~15000           | ~15 secondi   |
| PIN 6 cifre    | ~15000           | ~25 minuti    |

*Performance basate su CPU Intel i5, Windows 10, senza antivirus*
