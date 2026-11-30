// Código temporário para ver os logs funcionando. Remover depois.
//
// Rodar (PowerShell):
//
//	go run ./cmd/api                                                     # debug colorido
//	$env:LOG_LEVEL="info"; go run ./cmd/api                              # só info, warn e error
//	$env:APP_ENV="production"; $env:LOG_LEVEL="debug"; go run ./cmd/api  # JSON
//	Remove-Item Env:APP_ENV, Env:LOG_LEVEL                               # volta ao padrão
package main

import (
	"context"
	"emailn/internal/application/campaign"
	"emailn/internal/commons/application"
	"emailn/internal/commons/correlation"
	"emailn/internal/commons/worker"
	domaincampaign "emailn/internal/domain/campaign"
	"emailn/internal/infra/logger"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
)

// fakeRepository finge salvar a campanha; com fail=true simula o banco fora do ar.
type fakeRepository struct {
	fail bool
}

func (r *fakeRepository) Save(context.Context, *domaincampaign.Campaign) error {
	time.Sleep(time.Duration(10+rand.IntN(40)) * time.Millisecond) // simula a latência do banco
	if r.fail {
		return errors.New("database unavailable")
	}
	return nil
}

func newCreateCampaign(log *slog.Logger, repository domaincampaign.Repository) application.Executor[campaign.Input, campaign.Output] {
	uc, err := campaign.NewCreateCampaignUseCase(repository, log)
	if err != nil {
		panic(err)
	}
	return application.WithLogging("CreateCampaign", uc, log)
}

func main() {
	level := os.Getenv("LOG_LEVEL")
	if level == "" {
		level = "debug"
	}
	log, err := logger.New(logger.Config{Env: os.Getenv("APP_ENV"), Level: level})
	if err != nil {
		panic(err)
	}
	slog.SetDefault(log)

	ctx := context.Background()
	validInput := campaign.Input{
		Name:     "Black Friday",
		Contacts: []string{"a@example.com", "b@example.com"},
		Content:  "Descontos de até 50%!",
	}

	// Cenários 1 a 3: uma chamada por vez, cada uma com seu correlation id (sem worker).
	repository := &fakeRepository{}
	createCampaign := newCreateCampaign(log, repository)

	log.Info("1) sucesso")
	_, _ = createCampaign.Execute(correlation.WithID(ctx, uuid.NewString()), validInput)

	log.Info("2) erro de domínio (nome curto)")
	invalidInput := validInput
	invalidInput.Name = "BF"
	_, _ = createCampaign.Execute(correlation.WithID(ctx, uuid.NewString()), invalidInput)

	log.Info("3) erro de infraestrutura (banco fora do ar)")
	repository.fail = true
	_, _ = createCampaign.Execute(correlation.WithID(ctx, uuid.NewString()), validInput)

	// Cenário 4: 3 workers processando 6 campanhas em paralelo. Cada worker tem um
	// nome fixo no contexto e cada tarefa recebe um correlation id próprio.
	log.Info("4) workers em paralelo")
	runWorkers(ctx, log, newCreateCampaign(log, &fakeRepository{}), 3, []campaign.Input{
		{Name: "Natal", Contacts: []string{"a@example.com"}, Content: "Feliz Natal!"},
		{Name: "Ano Novo", Contacts: []string{"b@example.com"}, Content: "Feliz 2027!"},
		{Name: "Pá", Contacts: []string{"c@example.com"}, Content: "Nome curto"}, // erro de domínio
		{Name: "Carnaval", Contacts: []string{"d@example.com", "e@example.com"}, Content: "Folia!"},
		{Name: "Páscoa", Contacts: []string{"invalid"}, Content: "Chocolate"}, // e-mail inválido
		{Name: "Dia das Mães", Contacts: []string{"f@example.com"}, Content: "Presentes"},
	})
	log.Info("4) workers finalizados")
}

// runWorkers inicia `workers` goroutines que consomem as campanhas de um canal.
func runWorkers(ctx context.Context, log *slog.Logger, createCampaign application.Executor[campaign.Input, campaign.Output], workers int, inputs []campaign.Input) {
	jobs := make(chan campaign.Input)
	var wg sync.WaitGroup

	for i := 1; i <= workers; i++ {
		workerCtx := worker.WithName(ctx, fmt.Sprintf("worker-%d", i))
		wg.Go(func() {
			log.DebugContext(workerCtx, "worker started")
			for input := range jobs {
				jobCtx := correlation.WithID(workerCtx, uuid.NewString())
				_, _ = createCampaign.Execute(jobCtx, input)
			}
			log.DebugContext(workerCtx, "worker stopped")
		})
	}

	for _, input := range inputs {
		jobs <- input
	}
	close(jobs) // sinaliza aos workers que não há mais tarefas
	wg.Wait()
}
