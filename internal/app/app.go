package app

import (
	"complex/internal/client"
	"complex/internal/helper"
	"complex/internal/model"
	"complex/internal/sandbox"
	"complex/internal/transport"
	"complex/internal/ui"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

// Version содержит воспроизводимый идентификатор исходников сборки.
var Version = "dev"

// Run запускает GUI по умолчанию; headless предназначен только для проверок разработчика.
func Run(role string, args []string, stdout io.Writer) (runErr error) {
	flags := flag.NewFlagSet(role, flag.ContinueOnError)
	version := flags.Bool("version", false, "Идентификатор сборки")
	demoHelper := flags.Bool("demo-helper", false, "Встроенный безопасный помощник")
	lab := flags.Bool("lab", false, "Явный режим изолированной лабораторной сети")
	certFile := flags.String("cert", "", "Свой сертификат")
	keyFile := flags.String("key", "", "Свой закрытый ключ")
	caFile := flags.String("ca", "", "Доверенный CA")
	peer := flags.String("peer-sha256", "", "Зарегистрированный сертификат peer")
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
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("неожиданные аргументы")
	}
	if *version {
		_, err := io.WriteString(stdout, Version+"\n")
		return err
	}
	if *demoHelper {
		timer := time.NewTimer(60 * time.Second)
		defer timer.Stop()
		<-timer.C
		return nil
	}
	if strings.TrimSpace(*name) == "" || len(*name) > 80 || strings.IndexByte(*name, 0) >= 0 {
		return errors.New("неправильное имя учебного узла")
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
			controller, err := client.New(*data)
			if err != nil {
				return err
			}
			defer func() {
				if err := controller.Close(); runErr == nil {
					runErr = err
				}
			}()
			if *tokenFile != "" {
				node := client.Node{Name: *name, Address: *address, TokenFile: *tokenFile}
				if *lab {
					node.Laboratory = &transport.Laboratory{CertFile: *certFile, KeyFile: *keyFile, CAFile: *caFile, PeerSHA256: *peer}
				}
				if err = controller.Register(node); err != nil {
					return err
				}
			}
			return ui.Run(ui.Config{Role: role, Controller: controller, Context: ctx, Laboratory: *lab})
		}
		if *tokenFile == "" {
			return errors.New("нужен --token-file")
		}
		token, err := transport.ReadToken(*tokenFile)
		if err != nil {
			return err
		}
		var a model.Args
		decoder := json.NewDecoder(strings.NewReader(*argsJSON))
		decoder.DisallowUnknownFields()
		if err = decoder.Decode(&a); err != nil {
			return err
		}
		var trailing any
		if decoder.Decode(&trailing) != io.EOF {
			return errors.New("лишние данные параметров")
		}
		var out model.Response
		if *lab {
			out, err = transport.CallLaboratory(ctx, *address, token, *operation, a, transport.Laboratory{CertFile: *certFile, KeyFile: *keyFile, CAFile: *caFile, PeerSHA256: *peer})
		} else {
			out, err = transport.Call(ctx, *address, token, *operation, a)
		}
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
	if *lab {
		if err := transport.ValidateLaboratoryAddress(*address); err != nil {
			return err
		}
	} else {
		if err := model.ValidateAddress(*address); err != nil {
			return err
		}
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
	if *lab {
		engine.SetLaboratory()
	}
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
	defer func() {
		if err := engine.Close(); runErr == nil {
			runErr = err
		}
	}()
	listener, err := net.Listen("tcp4", *address)
	if err != nil {
		return err
	}
	defer listener.Close()
	if *lab {
		cfg, err := (transport.Laboratory{CertFile: *certFile, KeyFile: *keyFile, CAFile: *caFile, PeerSHA256: *peer}).TLSConfig(true, *address)
		if err != nil {
			return err
		}
		listener = tls.NewListener(listener, cfg)
	}
	tickDone := make(chan struct{})
	go func() {
		defer close(tickDone)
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
	defer func() { cancel(); <-tickDone }()
	server := transport.New(listener, token, engine.Execute)
	finished := make(chan struct{})
	var serveError error
	go func() { serveError = server.Serve(ctx); close(finished) }()
	defer func() {
		cancel()
		<-finished
		if runErr == nil {
			runErr = serveError
		}
	}()
	if *ready != "" {
		b, err := json.Marshal(struct {
			Address string
			Name    string
		}{listener.Addr().String(), *name})
		if err != nil {
			return err
		}
		if err = writeReady(*ready, b); err != nil {
			return err
		}
	}
	if *headless {
		select {
		case <-ctx.Done():
			<-finished
			return serveError
		case <-finished:
			return serveError
		}
	}

	err = ui.Run(ui.Config{Role: role, Engine: engine, Address: listener.Addr().String(), TokenFile: *tokenFile, Context: ctx, Laboratory: *lab})
	cancel()
	<-finished
	if err != nil {
		return err
	}
	return serveError
}

// writeReady публикует готовность атомарно, чтобы наблюдатель не прочитал частичный JSON.
func writeReady(destination string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(destination), ".complex-ready-*.tmp")
	if err != nil {
		return err
	}
	temporary := f.Name()
	defer os.Remove(temporary)
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(temporary, destination)
}
