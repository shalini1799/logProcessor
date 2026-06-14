package main

import (
    "bufio"
    "context"
    "os"
    "os/signal"
    "strings"
    "sync"
    "sync/atomic"
    "syscall"

    z "go.uber.org/zap"
)

var infoCount, warnCount, errorCount, totalCount, unknownCount int64

func main() {

    //logger 
    log, _ := z.NewProduction()
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    file, err := os.Open("test_log.txt")
    if err != nil {
        log.Fatal("Error opening the log file")
    }
    defer file.Close()

    ch := make(chan string, 100)
    var wg  sync.WaitGroup

    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

    go func(){
        <-sigChan
        log.Info("shutdown signal received")
        cancel()
    }()

    //spining worker pool with 5 workers
    for i:=0; i<5; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            worker(ch)
        }()
    }

    scanner := bufio.NewScanner(file)
    if scanner.Err()!=nil {
        log.Fatal("Unable to scan the file properly")
    }

Loop:
    for scanner.Scan() {
        select{
        case ch <- scanner.Text():
        case <-ctx.Done():
            break Loop
        }
    }

    close(ch)
    wg.Wait()

    log.Info("Log processing complete",
        z.Int64("INFO_lines", infoCount),
        z.Int64("WARN_lines", warnCount),
        z.Int64("ERROR_lines", errorCount),
        z.Int64("Total_Count_log", totalCount),
        z.Int64("UNKNOWN_lines", unknownCount),
    )

}

func worker(ch <-chan string) {
    for text := range ch {
        parseLogLine(text)
        atomic.AddInt64(&totalCount, 1)
    }   
}

func parseLogLine(text string) {
    parts := strings.Fields(text)

    logLevel := parts[1]

    switch logLevel {
    case "INFO":
        atomic.AddInt64(&infoCount, 1)
    case "WARN":
        atomic.AddInt64(&warnCount, 1)  
    case  "ERROR":
        atomic.AddInt64(&errorCount, 1)
    default:
        atomic.AddInt64(&unknownCount, 1)
    }
}
