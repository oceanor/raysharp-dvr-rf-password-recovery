package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Shellcode: stdcall(instance, filename, password) -> thiscall vtable[26]
var shellcodeOpen = []byte{
	0x55, 0x8B, 0xEC,
	0x8B, 0x4D, 0x08, // mov ecx, [ebp+8]
	0x8B, 0x01,       // mov eax, [ecx]
	0xFF, 0x75, 0x10, // push [ebp+0x10]
	0xFF, 0x75, 0x0C, // push [ebp+0x0C]
	0xFF, 0x50, 0x68, // call [eax+0x68]
	0x5D,
	0xC2, 0x0C, 0x00,
}

// Win32 constants
const (
	MEM_COMMIT             = 0x1000
	MEM_RESERVE            = 0x2000
	PAGE_EXECUTE_READWRITE = 0x40
	OFN_FILEMUSTEXIST      = 0x1000
	OFN_PATHMUSTEXIST      = 0x0800
	OFN_NOCHANGEDIR        = 0x0008
	MB_OK                  = 0x0
	MB_ICONINFORMATION     = 0x40
	MB_ICONERROR           = 0x10
	MB_ICONWARNING         = 0x30
)

// OPENFILENAMEA structure (simplified, 32-bit)
type OPENFILENAMEA struct {
	StructSize    uint32
	Owner         uintptr
	Instance      uintptr
	Filter        *byte
	CustomFilter  *byte
	MaxCustFilter uint32
	FilterIndex   uint32
	File          *byte
	MaxFile       uint32
	FileTitle     *byte
	MaxFileTitle  uint32
	InitialDir    *byte
	Title         *byte
	Flags         uint32
	FileOffset    uint16
	FileExtension uint16
	DefExt        *byte
	CustData      uintptr
	Hook          uintptr
	TemplateName  *byte
}

var (
	kernel32    *syscall.DLL
	comdlg32    *syscall.DLL
	user32dll   *syscall.DLL
	rsplayDLL   *syscall.DLL
	codeAddr    uintptr
	procCreate  *syscall.Proc
	procClose   *syscall.Proc
	procDestroy *syscall.Proc
	handle      uintptr
)

func main() {
	runtime.LockOSThread()

	// Check CLI args
	if len(os.Args) >= 3 {
		runCLI(os.Args[1], os.Args[2])
		return
	}
	if len(os.Args) == 2 && (os.Args[1] == "-h" || os.Args[1] == "--help") {
		printUsage()
		return
	}

	// No args or incomplete -> GUI mode
	runGUI()
}

func printUsage() {
	fmt.Println("╔══════════════════════════════════════════════════════╗")
	fmt.Println("║          RF CRACK - Raysharp .RF Password Tool       ║")
	fmt.Println("╚══════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("Uso CLI:")
	fmt.Println("  rfcrack.exe <file_video.rf> <password_list.txt>")
	fmt.Println()
	fmt.Println("Uso GUI:")
	fmt.Println("  rfcrack.exe")
	fmt.Println("  (si aprono le finestre di selezione file)")
	fmt.Println()
	fmt.Println("Formato password_list.txt: una password per riga")
}

func initDLL() bool {
	// Usa la DLL nella directory corrente del progetto
	exePath, err := os.Executable()
	if err != nil {
		fmt.Printf("[ERRORE] Impossibile ottenere il path dell'eseguibile: %v\n", err)
		return false
	}
	projectDir := filepath.Dir(exePath)
	dllPath := filepath.Join(projectDir, "RSPlay.dll")

	kernel32 = syscall.MustLoadDLL("kernel32.dll")
	setDllDir := kernel32.MustFindProc("SetDllDirectoryW")
	dirW, _ := syscall.UTF16PtrFromString(projectDir)
	setDllDir.Call(uintptr(unsafe.Pointer(dirW)))

	var loadErr error
	rsplayDLL, loadErr = syscall.LoadDLL(dllPath)
	if loadErr != nil {
		fmt.Printf("[ERRORE] Impossibile caricare RSPlay.dll: %v\n", loadErr)
		fmt.Printf("[INFO] Assicurati che RSPlay.dll sia nella stessa directory di rfcrack.exe\n")
		return false
	}

	virtualAlloc := kernel32.MustFindProc("VirtualAlloc")
	codeAddr, _, _ = virtualAlloc.Call(0, 4096, MEM_COMMIT|MEM_RESERVE, PAGE_EXECUTE_READWRITE)
	if codeAddr == 0 {
		fmt.Println("[ERRORE] VirtualAlloc fallito")
		return false
	}
	for i, b := range shellcodeOpen {
		*(*byte)(unsafe.Pointer(codeAddr + uintptr(i))) = b
	}

	procInit, _ := rsplayDLL.FindProc("RSPlayInitPlayLib")
	procCreate, _ = rsplayDLL.FindProc("RSPlayCreatePlayInstance")
	procClose, _ = rsplayDLL.FindProc("RSPlayClosePlayFile")
	procDestroy, _ = rsplayDLL.FindProc("RSPlayDestroyPlayInstance")

	procInit.Call(4, 0, 0)
	handle, _, _ = procCreate.Call(0)
	if handle == 0 {
		fmt.Println("[ERRORE] RSPlayCreatePlayInstance fallito")
		return false
	}

	return true
}

func cleanupDLL() {
	if handle != 0 {
		procClose.Call(handle)
		procDestroy.Call(handle)
	}
	if rsplayDLL != nil {
		procDeinit, _ := rsplayDLL.FindProc("RSPlayDeinitPlayLib")
		if procDeinit != nil {
			procDeinit.Call()
		}
	}
}

func getErrorString(ret int32) string {
	switch ret {
	case -7:
		return "PASSWORD ERRATA"
	case 0:
		return "TROVATA!"
	default:
		return fmt.Sprintf("ERRORE (%d)", ret)
	}
}

func tryPassword(rfFile string, pwd string) int32 {
	procClose.Call(handle)

	fileBytes := append([]byte(rfFile), 0)
	filePtr := uintptr(unsafe.Pointer(&fileBytes[0]))
	pwdBytes := append([]byte(pwd), 0)
	pwdPtr := uintptr(unsafe.Pointer(&pwdBytes[0]))

	ret, _, _ := syscall.SyscallN(codeAddr, handle, filePtr, pwdPtr)
	return int32(ret)
}

func loadPasswords(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var passwords []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			passwords = append(passwords, line)
		}
	}
	return passwords, scanner.Err()
}

func bruteForce(rfFile string, passwords []string) string {
	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════════════════╗")
	fmt.Println("║              RF CRACK - Attacco in corso             ║")
	fmt.Println("╚══════════════════════════════════════════════════════╝")
	fmt.Printf("  File video:  %s\n", rfFile)
	fmt.Printf("  Password:    %d candidati\n", len(passwords))
	fmt.Println("  Codici: -7=sbagliata  0=TROVATA!")
	fmt.Println(strings.Repeat("─", 56))

	t0 := time.Now()

	// Phase 1: Wordlist
	fmt.Printf("\n[*] Fase 1: Wordlist (%d password)\n", len(passwords))
	for i, pwd := range passwords {
		ret := tryPassword(rfFile, pwd)
		if ret == 0 {
			elapsed := time.Since(t0)
			fmt.Printf("\n  ██████████████████████████████████████████████████\n")
			fmt.Printf("  ██  PASSWORD TROVATA: %-26s ██\n", pwd)
			fmt.Printf("  ██  Tentativi: %-6d  Tempo: %-18s ██\n", i+1, elapsed.Round(time.Millisecond))
			fmt.Printf("  ██████████████████████████████████████████████████\n\n")
			return pwd
		} else {
			fmt.Printf("  [%d/%d] %s -> %s\n", i+1, len(passwords), pwd, getErrorString(ret))
		}
		if (i+1)%50 == 0 || i+1 == len(passwords) {
			elapsed := time.Since(t0).Seconds()
			rate := float64(i+1) / elapsed
			fmt.Printf("  Progresso: %.1f pwd/s\n", rate)
		}
	}

	// Phase 2: 4-digit PINs
	fmt.Println("\n[*] Fase 2: PIN 4 cifre (0000-9999)")
	t1 := time.Now()
	buf := []byte("0000\x00")
	for i := 0; i < 10000; i++ {
		buf[0] = byte('0' + i/1000)
		buf[1] = byte('0' + (i/100)%10)
		buf[2] = byte('0' + (i/10)%10)
		buf[3] = byte('0' + i%10)

		procClose.Call(handle)
		fileBytes := append([]byte(rfFile), 0)
		filePtr := uintptr(unsafe.Pointer(&fileBytes[0]))
		pwdPtr := uintptr(unsafe.Pointer(&buf[0]))
		ret, _, _ := syscall.SyscallN(codeAddr, handle, filePtr, pwdPtr)

		if int32(ret) == 0 {
			pwd := string(buf[:4])
			elapsed := time.Since(t0)
			fmt.Printf("\n  ██████████████████████████████████████████████████\n")
			fmt.Printf("  ██  PASSWORD TROVATA: %-26s ██\n", pwd)
			fmt.Printf("  ██  Tentativi: %-6d  Tempo: %-18s ██\n", len(passwords)+i+1, elapsed.Round(time.Millisecond))
			fmt.Printf("  ██████████████████████████████████████████████████\n\n")
			return pwd
		} else {
			if i%100 == 99 || i < 10 { // Output ogni 100 tentativi o primi 10
				fmt.Printf("  PIN %s -> %s\n", string(buf[:4]), getErrorString(int32(ret)))
			}
		}
		if i%1000 == 999 {
			elapsed := time.Since(t1).Seconds()
			rate := float64(i+1) / elapsed
			fmt.Printf("  [%d/10000] %.1f/s\n", i+1, rate)
		}
	}

	// Phase 3: 6-digit PINs
	fmt.Println("\n[*] Fase 3: PIN 6 cifre (000000-999999)")
	t2 := time.Now()
	buf = []byte("000000\x00")
	for i := 0; i < 1000000; i++ {
		buf[0] = byte('0' + i/100000)
		buf[1] = byte('0' + (i/10000)%10)
		buf[2] = byte('0' + (i/1000)%10)
		buf[3] = byte('0' + (i/100)%10)
		buf[4] = byte('0' + (i/10)%10)
		buf[5] = byte('0' + i%10)

		procClose.Call(handle)
		fileBytes := append([]byte(rfFile), 0)
		filePtr := uintptr(unsafe.Pointer(&fileBytes[0]))
		pwdPtr := uintptr(unsafe.Pointer(&buf[0]))
		ret, _, _ := syscall.SyscallN(codeAddr, handle, filePtr, pwdPtr)

		if int32(ret) == 0 {
			pwd := string(buf[:6])
			elapsed := time.Since(t0)
			fmt.Printf("\n  ██████████████████████████████████████████████████\n")
			fmt.Printf("  ██  PASSWORD TROVATA: %-26s ██\n", pwd)
			fmt.Printf("  ██  Tempo totale: %-28s ██\n", elapsed.Round(time.Millisecond))
			fmt.Printf("  ██████████████████████████████████████████████████\n\n")
			return pwd
		} else {
			if i%10000 == 9999 || i < 10 { // Output ogni 10000 tentativi o primi 10
				fmt.Printf("  PIN %s -> %s\n", string(buf[:6]), getErrorString(int32(ret)))
			}
		}
		if i%10000 == 9999 {
			elapsed := time.Since(t2).Seconds()
			rate := float64(i+1) / elapsed
			eta := float64(1000000-i-1) / rate
			fmt.Printf("  [%d/1000000] %.1f/s ETA=%.0fs\n", i+1, rate, eta)
		}
	}

	totalTime := time.Since(t0)
	fmt.Printf("\n[!] Nessuna password trovata. Tempo totale: %s\n", totalTime.Round(time.Second))
	return ""
}

// ==================== CLI MODE ====================

func runCLI(rfFile, pwFile string) {
	fmt.Println("╔══════════════════════════════════════════════════════╗")
	fmt.Println("║        RF CRACK - Raysharp .RF Password Tool         ║")
	fmt.Println("║                    Modalita' CLI                     ║")
	fmt.Println("╚══════════════════════════════════════════════════════╝")

	if _, err := os.Stat(rfFile); os.IsNotExist(err) {
		fmt.Printf("[ERRORE] File video non trovato: %s\n", rfFile)
		return
	}
	passwords, err := loadPasswords(pwFile)
	if err != nil {
		fmt.Printf("[ERRORE] Impossibile leggere wordlist: %v\n", err)
		return
	}
	if len(passwords) == 0 {
		fmt.Println("[ERRORE] Wordlist vuota!")
		return
	}

	if !initDLL() {
		return
	}
	defer cleanupDLL()

	result := bruteForce(rfFile, passwords)
	if result != "" {
		fmt.Printf("[OK] Password: %s\n", result)
	}
}

// ==================== GUI MODE ====================

func msgBox(title, text string, flags uint32) {
	if user32dll == nil {
		user32dll = syscall.MustLoadDLL("user32.dll")
	}
	msgBoxA := user32dll.MustFindProc("MessageBoxA")
	tBytes := append([]byte(title), 0)
	mBytes := append([]byte(text), 0)
	msgBoxA.Call(0,
		uintptr(unsafe.Pointer(&mBytes[0])),
		uintptr(unsafe.Pointer(&tBytes[0])),
		uintptr(flags))
}

func openFileDialog(title, filter, initialDir string) string {
	if comdlg32 == nil {
		comdlg32 = syscall.MustLoadDLL("comdlg32.dll")
	}
	getOpenFileName := comdlg32.MustFindProc("GetOpenFileNameA")

	fileBuf := make([]byte, 512)
	filterBytes := append([]byte(filter), 0)
	titleBytes := append([]byte(title), 0)
	dirBytes := append([]byte(initialDir), 0)

	ofn := OPENFILENAMEA{
		Filter:     &filterBytes[0],
		File:       &fileBuf[0],
		MaxFile:    uint32(len(fileBuf)),
		Title:      &titleBytes[0],
		InitialDir: &dirBytes[0],
		Flags:      OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST | OFN_NOCHANGEDIR,
	}
	ofn.StructSize = uint32(unsafe.Sizeof(ofn))

	ret, _, _ := getOpenFileName.Call(uintptr(unsafe.Pointer(&ofn)))
	if ret == 0 {
		return ""
	}

	// Extract null-terminated string
	result := ""
	for _, b := range fileBuf {
		if b == 0 {
			break
		}
		result += string(rune(b))
	}
	return result
}

func runGUI() {
	fmt.Println("╔══════════════════════════════════════════════════════╗")
	fmt.Println("║        RF CRACK - Raysharp .RF Password Tool         ║")
	fmt.Println("║                    Modalita' GUI                     ║")
	fmt.Println("╚══════════════════════════════════════════════════════╝")
	fmt.Println()

	// Step 1: Select RF file
	fmt.Println("[*] Seleziona il file video .RF cifrato...")
	rfFilter := "File RF\x00*.rf\x00Tutti i file\x00*.*\x00\x00"
	rfFile := openFileDialog("Seleziona file video .RF cifrato", rfFilter, `C:\Users\ocean\Desktop\rf`)
	if rfFile == "" {
		fmt.Println("[!] Nessun file selezionato. Uscita.")
		return
	}
	fmt.Printf("  File video: %s\n", rfFile)

	// Step 2: Select password list
	fmt.Println("[*] Seleziona il file con la lista password...")
	pwFilter := "File testo\x00*.txt\x00Tutti i file\x00*.*\x00\x00"
	pwFile := openFileDialog("Seleziona lista password (una per riga)", pwFilter, `C:\Users\ocean\Desktop\rf`)
	if pwFile == "" {
		fmt.Println("[!] Nessun file selezionato. Uscita.")
		return
	}
	fmt.Printf("  Password list: %s\n", pwFile)

	// Load passwords
	passwords, err := loadPasswords(pwFile)
	if err != nil {
		msg := fmt.Sprintf("Errore leggendo la wordlist:\n%v", err)
		msgBox("RF Crack - Errore", msg, MB_OK|MB_ICONERROR)
		fmt.Printf("[ERRORE] %v\n", err)
		return
	}
	if len(passwords) == 0 {
		msgBox("RF Crack - Errore", "La wordlist e' vuota!", MB_OK|MB_ICONWARNING)
		fmt.Println("[ERRORE] Wordlist vuota!")
		return
	}

	fmt.Printf("  Caricate %d password\n", len(passwords))

	// Init DLL
	if !initDLL() {
		msgBox("RF Crack - Errore", "Impossibile inizializzare RSPlay.dll.\nAssicurati che RSPlay.dll sia nella stessa directory di rfcrack.exe", MB_OK|MB_ICONERROR)
		return
	}
	defer cleanupDLL()

	// Run brute force
	result := bruteForce(rfFile, passwords)

	if result != "" {
		msg := fmt.Sprintf("PASSWORD TROVATA!\n\n%s", result)
		msgBox("RF Crack - Successo!", msg, MB_OK|MB_ICONINFORMATION)
	} else {
		msgBox("RF Crack", "Nessuna password trovata nella lista fornita\ne nei PIN numerici fino a 6 cifre.", MB_OK|MB_ICONWARNING)
	}
}
