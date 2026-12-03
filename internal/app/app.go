package app

import (
	"complex/internal/helper"
	"complex/internal/model"
	"complex/internal/sandbox"
	"complex/internal/transport"
	"complex/internal/ui"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"time"
)

// Run запускает GUI по умолчанию; headless предназначен только для проверок разработчика.
func Run(role string, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet(role, flag.ContinueOnError)
	demoHelper := flags.Bool("demo-helper", false, "Встроенный безопасный помощник")
	headless := flags.Bool("headless", false, "Проверки без GUI")
	data := flags.String("data", filepath.Join("data", role), "Собственный каталог состояния")
	address := flags.String("address", "127.0.0.1:0", "Явный IPv4 loopback endpoint")
	tokenFile := flags.String("token-file", "", "Отдельный файл доверенного токена")
	ready := flags.String("ready", "", "Файл готовности для интеграционных тестов")
	operation := flags.String("operation", "N12", "Стабильный ID безопасного действия")
	argsJSON := flags.String("args", "{}", "JSON типизированных параметров")
	name := flags.String("name", "УЧЕБНЫЙ УЗЕЛ", "Имя учебного агента")
	lifetime := flags.Duration("lifetime", 0, "Ограничение времени тестового процесса")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("неожиданные аргументы")
	}
	if *demoHelper {
		timer := time.NewTimer(60 * time.Second)
		defer timer.Stop()
		<-timer.C
		return nil
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if *lifetime > 0 {
		var stop context.CancelFunc
		ctx, stop = context.WithTimeout(ctx, *lifetime)
		defer stop()
	}
	if role == "Client" {
		if !*headless {
			return ui.Run(role)
		}
		if *tokenFile == "" {
			return errors.New("нужен --token-file")
		}
		token, err := transport.ReadToken(*tokenFile)
		if err != nil {
			return err
		}
		var a model.Args
		if err = json.Unmarshal([]byte(*argsJSON), &a); err != nil {
			return err
		}
		out, err := transport.Call(ctx, *address, token, *operation, a)
		if err != nil {
			return err
		}
		if err = json.NewEncoder(stdout).Encode(out); err != nil {
			return err
		}
		if !out.OK {
			return errors.New("действие отклонено")
		}
		return nil
	}
	if err := model.ValidateAddress(*address); err != nil {
		return err
	}
	if err := os.MkdirAll(*data, 0700); err != nil {
		return err
	}
	if *tokenFile == "" {
		*tokenFile = filepath.Join(*data, "token.txt")
	}
	token, err := transport.ReadToken(*tokenFile)
	if os.IsNotExist(err) {
		token, err = transport.CreateToken(*tokenFile)
	}
	if err != nil {
		return err
	}
	engine := model.New(*name)
	box, err := sandbox.New(*data)
	if err != nil {
		return err
	}
	h, err := helper.New()
	if err != nil {
		_ = box.Close()
		return err
	}
	engine.Attach(box, h)
	defer engine.Close()
	listener, err := net.Listen("tcp4", *address)
	if err != nil {
		return err
	}
	defer listener.Close()
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				engine.Tick(now)
			}
		}
	}()
	server := transport.New(listener, token, engine.Execute)
	finished := make(chan error, 1)
	go func() { finished <- server.Serve(ctx) }()
	if *ready != "" {
		b, err := json.Marshal(struct {
			Address string
			Name    string
		}{listener.Addr().String(), *name})
		if err != nil {
			return err
		}
		if err = os.WriteFile(*ready, b, 0600); err != nil {
			return err
		}
	}
	if *headless {
		select {
		case <-ctx.Done():
			return <-finished
		case err := <-finished:
			return err
		}
	}
	fmt.Fprintf(stdout, "Учебный агент %s: %s\n", *name, listener.Addr())
	err = ui.Run(role)
	cancel()
	serveErr := <-finished
	if err != nil {
		return err
	}
	return serveErr
}

// BuildTime помечает версии отчётов без доступа к окружению пользователя.
var BuildTime = time.Time{}
