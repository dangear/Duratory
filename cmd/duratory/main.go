package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	ffprobe "github.com/vansante/go-ffprobe"
)

type ProcessStats struct {
	TotalFiles        int
	Scanned           int
	Processed         int
	ProcessedDuration float64
	Errors            []FileError
	mu                sync.RWMutex
}

type FileError struct {
	Filename string
	Error    error
}

type FolderInfo struct {
	Path       string
	TotalSize  float64
	FileCount  int
	Subfolders map[string]*FolderInfo
	mu         sync.RWMutex
}

type AtomicFloat64 struct {
	value atomic.Value
}

// Configs
const (
	maxWorkers = 100
	// fileProcessTimeout  = 60 * time.Second
	globalTimeout       = 60 * time.Minute
	progressUpdateDelay = 1000 * time.Millisecond
)

func main() {
	var folderPath string

	// Set params from attributes
	flag.StringVar(&folderPath, "path", "", "Folder for calculate")
	flag.StringVar(&folderPath, "p", "", "Folder for calculate (short)")
	flag.Parse()

	if folderPath == "" {
		fmt.Println("Error: use requared argument --path / -p to set folder for calculate")
		// flag.Usage()
		os.Exit(1)
	}

	// Create context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// SIGTERM logic
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n\n⚠️  Stopping program...")
		cancel()
	}()

	// Контекст с общим таймаутом
	timeoutCtx, timeoutCancel := context.WithTimeout(ctx, globalTimeout)
	defer timeoutCancel()

	// Создаем корневую папку для хранения информации
	rootFolder := &FolderInfo{
		Path:       folderPath,
		Subfolders: make(map[string]*FolderInfo),
	}

	totalDuration, stats, err := calculateVideoDurations(timeoutCtx, folderPath, rootFolder)
	if err != nil {
		if err == context.DeadlineExceeded {
			fmt.Printf("\n⚠️  Awaiting timeout. Parted result:\n")
		} else if err == context.Canceled {
			fmt.Printf("\n⚠️  Operation cancel. Parted result:\n")
		} else {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	}

	printResults(totalDuration, stats, rootFolder)

}

func calculateVideoDurations(ctx context.Context, folderPath string, folderInfo *FolderInfo) (float64, *ProcessStats, error) {
	stats := NewProcessStats()

	// Check folder
	if err := validateFolder(folderPath); err != nil {
		return 0, stats, err
	}

	fmt.Printf("\r📁 Root folder: %s", folderPath)

	// Get struct
	fmt.Printf("\rGetting folder structure...\033[K")
	filesByFolder, totalFiles, err := getFolderStructure(folderPath)
	if err != nil {
		return 0, stats, fmt.Errorf("\rError getting folder structure: %w", err)
	}

	if totalFiles == 0 {
		return 0, stats, fmt.Errorf("\rVideo files not found in this folder")
	}

	stats.TotalFiles = totalFiles
	fmt.Printf("\rFind video files in folder: %d\033[K", totalFiles)

	// Создаем структуру папок с правильными счетчиками файлов
	buildFolderStructure(folderInfo, filesByFolder)

	// Суммируем файлы из подпапок в родительских папках
	summarizeFileCounts(folderInfo)

	// Обрабатываем файлы для каждой папки
	var totalDuration float64

	// Run progress bar
	progressCtx, progressCancel := context.WithCancel(ctx)
	defer progressCancel()
	go showProgress(progressCtx, stats, &totalDuration)

	for folderPath, files := range filesByFolder {
		if len(files) == 0 {
			continue
		}

		// Обрабатываем файлы в папке
		folderDuration, err := processFilesConcurrently(ctx, files, stats, folderInfo, folderPath)
		if err != nil {
			fmt.Printf("⚠️  Error processing folder %s: %v\n", folderPath, err)
		}

		// Обновляем информацию о папке и всех ее родителях
		updateFolderInfo(folderInfo, folderPath, folderDuration, len(files))
		totalDuration += folderDuration
	}

	if stats.Processed == 0 {
		return 0, stats, fmt.Errorf("\rCan't process files")
	}

	return totalDuration, stats, nil
}

func summarizeFileCounts(folder *FolderInfo) int {
	totalFiles := 0

	// Count subfolders
	for _, subfolder := range folder.Subfolders {
		subfolderFiles := summarizeFileCounts(subfolder)
		totalFiles += subfolderFiles
	}

	// get self
	folder.mu.Lock()
	// if folder.Path != "." {
	folder.FileCount += totalFiles
	// } else {
	// 	folder.FileCount += totalFiles
	// }
	folder.mu.Unlock()

	return folder.FileCount
}

func getFolderStructure(rootPath string) (map[string][]string, int, error) {
	videoExts := getVideoExtensions()
	filesByFolder := make(map[string][]string)
	totalFiles := 0

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			log.Printf("⚠️  Bad permissions for %s: %v", path, err)
			return nil
		}

		if info.IsDir() {
			// Skip hidden folders
			if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			// init map for folder
			filesByFolder[path] = []string{}
			return nil
		}

		// Skip hidden files
		if strings.HasPrefix(info.Name(), ".") {
			return nil
		}

		// Check extension
		ext := strings.ToLower(filepath.Ext(path))
		if videoExts[ext] {
			folder := filepath.Dir(path)
			filesByFolder[folder] = append(filesByFolder[folder], path)
			totalFiles++
		}

		return nil
	})

	return filesByFolder, totalFiles, err
}

func buildFolderStructure(rootFolder *FolderInfo, filesByFolder map[string][]string) {
	// Create folders
	for folderPath := range filesByFolder {
		if folderPath == rootFolder.Path {
			continue
		}

		relPath, _ := filepath.Rel(rootFolder.Path, folderPath)
		parts := strings.Split(relPath, string(filepath.Separator))

		current := rootFolder
		for _, part := range parts {
			current.mu.Lock()
			if _, exists := current.Subfolders[part]; !exists {
				current.Subfolders[part] = &FolderInfo{
					Path:       filepath.Join(current.Path, part),
					Subfolders: make(map[string]*FolderInfo),
				}
			}
			subfolder := current.Subfolders[part]
			current.mu.Unlock()
			current = subfolder
		}

		// Init counter for current folder
		current.mu.Lock()
		current.FileCount = len(filesByFolder[folderPath])
		current.mu.Unlock()
	}

	// Init counter for root folder
	rootFolder.mu.Lock()
	rootFolder.FileCount = len(filesByFolder[rootFolder.Path])
	rootFolder.mu.Unlock()
}

func updateFolderInfo(rootFolder *FolderInfo, folderPath string, duration float64, fileCount int) {
	// Refresh current folder
	relPath, _ := filepath.Rel(rootFolder.Path, folderPath)
	parts := strings.Split(relPath, string(filepath.Separator))

	// Refresh all roots folders
	current := rootFolder

	// Refresh root
	current.mu.Lock()
	current.TotalSize += duration
	current.mu.Unlock()

	// Refresh other
	for i, part := range parts {
		current.mu.RLock()
		subfolder, exists := current.Subfolders[part]
		current.mu.RUnlock()

		if !exists {
			return
		}

		subfolder.mu.Lock()
		// if last folder in chain
		if i == len(parts)-1 {
			subfolder.TotalSize += duration
		} else {
			// Для промежуточных папок добавляем длительность
			// но не меняем FileCount - он уже установлен в buildFolderStructure
			subfolder.TotalSize += duration
		}
		subfolder.mu.Unlock()

		current = subfolder
	}
}

func processFilesConcurrently(ctx context.Context, files []string, stats *ProcessStats, folderInfo *FolderInfo, folderPath string) (float64, error) {
	var (
		folderDuration float64
		totalMutex     sync.Mutex
		wg             sync.WaitGroup
		fileChan       = make(chan string, len(files))
		semaphore      = make(chan struct{}, maxWorkers)
	)

	// Fill channel
	for _, file := range files {
		fileChan <- file
	}
	close(fileChan)

	// Processer counter
	processed := int32(0)

	// Check files
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for file := range fileChan {
				select {
				case <-ctx.Done():
					return
				case semaphore <- struct{}{}:
					duration, err := processSingleFile(ctx, file)

					totalMutex.Lock()
					stats.Scanned++
					if err != nil {
						stats.AddError(filepath.Base(file), err)
						fmt.Printf("❌ %s: %v\n", filepath.Base(file), err)
					} else {
						folderDuration += duration
						stats.Processed++
						stats.ProcessedDuration += duration

						// Print file info
						// printFileInfo(stats.Processed, filepath.Base(file), duration)
					}
					totalMutex.Unlock()

					<-semaphore
					atomic.AddInt32(&processed, 1)
				}
			}
		}(i)
	}

	// Ожидаем завершения воркеров
	wg.Wait()

	// Check context
	select {
	case <-ctx.Done():
		return folderDuration, ctx.Err()
	default:
	}

	return folderDuration, nil
}

func showProgress(ctx context.Context, stats *ProcessStats, totalDuration *float64) {
	ticker := time.NewTicker(progressUpdateDelay)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("\r\033[K")
			return
		case <-ticker.C:
			stats.mu.RLock()
			// processed := stats.Processed
			scanned := stats.Scanned
			totalFiles := stats.TotalFiles
			// duration := *totalDuration
			stats.mu.RUnlock()

			percent := float64(scanned) / float64(totalFiles) * 100

			// hours := int(duration / 3600)
			// minutes := int((duration - float64(hours*3600)) / 60)
			// seconds := int(duration) % 60

			// Простой прогресс без бара
			fmt.Printf("\r📊 Files: %d/%d scanned | %5.1f%%",
				scanned, totalFiles, percent)
		}
	}
}

func printFileInfo(index int, filename string, duration float64) {
	hours := int(duration / 3600)
	minutes := int((duration - float64(hours*3600)) / 60)
	seconds := int(duration) % 60

	// Обрезаем длинные имена файлов
	displayName := filename
	if len(displayName) > 50 {
		displayName = "..." + displayName[len(displayName)-47:]
	}

	fmt.Printf("  │ %03d │ %-50s │ %02d:%02d:%02d\n",
		index, displayName, hours, minutes, seconds)
}

func printResults(totalDuration float64, stats *ProcessStats, rootFolder *FolderInfo) {
	fmt.Printf("\r\033[K") // Очищаем строку

	// Выводим ошибки, если есть
	errors := stats.GetErrors()
	if len(errors) > 0 {
		fmt.Printf("\n⚠️  Processing errors (%d from %d files):\n",
			len(errors), stats.Scanned)
		for i, fileErr := range errors {
			fmt.Printf("  %d. %s: %v\n", i+1, fileErr.Filename, fileErr.Error)
		}
		fmt.Println()
	}

	// fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("\r📊 FOLDER STATISTICS:")
	fmt.Println(strings.Repeat("-", 80))

	// Выводим иерархию папок
	printFolderHierarchy(rootFolder, "", true)

	fmt.Println(strings.Repeat("-", 80))
	fmt.Println("📈 GLOBAL STATISTICS:")
	fmt.Printf("   Total video files: %d\n", stats.TotalFiles)
	fmt.Printf("   Successfully processed: %d\n", stats.Processed)
	fmt.Printf("   Errors: %d\n", len(errors))

	fmt.Println("\n⏱️  TOTAL DURATION:")
	// fmt.Printf("   Seconds: %.2f\n", totalDuration)
	fmt.Printf("   %s\n", SecondsToString(int(math.Ceil(totalDuration))))

	// hours := int(totalDuration / 3600)
	// minutes := int((totalDuration - float64(hours*3600)) / 60)
	// seconds := int(totalDuration) % 60

	// fmt.Printf("   Format HH:MM:SS: %02d:%02d:%02d\n", hours, minutes, seconds)
	// fmt.Printf("   Hours: %.2f\n", totalDuration/3600)

	// if hours > 0 {
	// 	days := float64(hours) / 24
	// 	fmt.Printf("   Days (24h): %.1f\n", days)
	// }

	// if stats.Processed > 0 {
	// 	average := stats.ProcessedDuration / float64(stats.Processed)
	// 	fmt.Printf("\n📊 Average file duration: %.1f sec (%02d:%02d)\n",
	// 		average, int(average/60), int(average)%60)
	// }
}

func SecondsToString(sec int) string {
	if sec == 0 {
		return "0 seconds"
	}

	units := []struct {
		name  string
		value int
	}{
		{"month", 30 * 24 * 60 * 60}, // 30 days
		{"week", 7 * 24 * 60 * 60},
		{"day", 24 * 60 * 60},
		{"hour", 60 * 60},
		{"minute", 60},
		{"second", 1},
	}

	var parts []string
	for _, unit := range units {
		if sec >= unit.value {
			count := sec / unit.value
			sec %= unit.value
			if count == 1 {
				parts = append(parts, fmt.Sprintf("%d %s", count, unit.name))
			} else {
				parts = append(parts, fmt.Sprintf("%d %ss", count, unit.name))
			}
		}
	}

	return strings.Join(parts, " ")
}

func printFolderHierarchy(folder *FolderInfo, prefix string, isLast bool) {
	// Определяем символы для отрисовки дерева
	var connector string
	if prefix == "" {
		connector = "📁 "
	} else if isLast {
		connector = "└─📂 "
	} else {
		connector = "├─📂 "
	}

	// Выводим информацию о папке
	hours := int(folder.TotalSize / 3600)
	minutes := int((folder.TotalSize - float64(hours*3600)) / 60)
	seconds := int(folder.TotalSize) % 60

	// log.Println(folder.Path, folder.FileCount, "path:", filepath.Base(folder.Path))

	folderName := filepath.Base(folder.Path)
	if folderName == "." {
		folderName = "(root)"
	}

	totalFiles := folder.FileCount

	// Убираем вывод, если папка пустая
	if totalFiles == 0 && folder.TotalSize == 0 {
		return
	}

	fmt.Printf("%s%s%-50s %6d files %02d:%02d:%02d\n",
		prefix, connector, folderName,
		totalFiles, hours, minutes, seconds)

	// Выводим подпапки
	subfolders := getSortedSubfolders(folder)
	for i, subfolderName := range subfolders {
		subfolder := folder.Subfolders[subfolderName]
		isLastSubfolder := i == len(subfolders)-1

		var newPrefix string
		if isLast {
			newPrefix = prefix + " "
		} else {
			newPrefix = prefix + "│ "
		}

		printFolderHierarchy(subfolder, newPrefix, isLastSubfolder)
	}
}

func getSortedSubfolders(folder *FolderInfo) []string {
	folder.mu.RLock()
	defer folder.mu.RUnlock()

	subfolders := make([]string, 0, len(folder.Subfolders))
	for name := range folder.Subfolders {
		subfolders = append(subfolders, name)
	}

	// Сортируем по имени
	for i := 0; i < len(subfolders)-1; i++ {
		for j := i + 1; j < len(subfolders); j++ {
			if strings.ToLower(subfolders[i]) > strings.ToLower(subfolders[j]) {
				subfolders[i], subfolders[j] = subfolders[j], subfolders[i]
			}
		}
	}

	return subfolders
}

func NewAtomicFloat64() *AtomicFloat64 {
	af := &AtomicFloat64{}
	af.value.Store(float64(0))
	return af
}

func (af *AtomicFloat64) Add(delta float64) float64 {
	for {
		old := af.value.Load().(float64)
		new := old + delta
		if af.value.CompareAndSwap(old, new) {
			return new
		}
	}
}

func (af *AtomicFloat64) Load() float64 {
	return af.value.Load().(float64)
}

func (af *AtomicFloat64) Store(val float64) {
	af.value.Store(val)
}

func processSingleFile(ctx context.Context, filePath string) (float64, error) {
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		duration, err := getVideoDuration(ctx, filePath)
		if err == nil {
			return duration, nil
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(time.Duration(attempt) * time.Second):
		}
	}
	return 0, fmt.Errorf("after 3 retry: %w", lastErr)
}

func getVideoDuration(ctx context.Context, filePath string) (float64, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return 0, fmt.Errorf("\rFile is not exist")
	}

	info, err := os.Stat(filePath)
	if err != nil {
		return 0, fmt.Errorf("\rCan't get file information: %w", err)
	}

	if info.Size() == 0 {
		return 0, fmt.Errorf("\rFile is empty")
	}

	data, err := ffprobe.GetProbeDataContext(ctx, filePath)
	if err != nil {
		return 0, fmt.Errorf("\rAnalyze error: %w", err)
	}

	if data.Format == nil || data.Format.DurationSeconds <= 0 {
		return 0, fmt.Errorf("\rCan't get duration")
	}

	return data.Format.DurationSeconds, nil
}

func NewProcessStats() *ProcessStats {
	return &ProcessStats{
		Errors: make([]FileError, 0),
	}
}

func (s *ProcessStats) AddError(filename string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Errors = append(s.Errors, FileError{Filename: filename, Error: err})
}

func (s *ProcessStats) GetErrors() []FileError {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Errors
}

func validateFolder(folderPath string) error {
	info, err := os.Stat(folderPath)
	if err != nil {
		return fmt.Errorf("\rCan't get folder info: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("\rpath '%s' is not folder", folderPath)
	}
	return nil
}

func getVideoExtensions() map[string]bool {
	return map[string]bool{
		".mp4": true, ".avi": true, ".mkv": true, ".mov": true,
		".wmv": true, ".flv": true, ".webm": true, ".m4v": true,
		".mpg": true, ".mpeg": true, ".3gp": true, ".ts": true,
		".mts": true, ".m2ts": true, ".vob": true, ".ogv": true,
		".divx": true, ".xvid": true, ".asf": true, ".rm": true,
		".rmvb": true, ".mxf": true, ".mp2": true, ".mpv": true,
		".m2v": true, ".m4p": true, ".m4b": true, ".f4v": true,
		".f4p": true, ".f4a": true, ".f4b": true,
	}
}
