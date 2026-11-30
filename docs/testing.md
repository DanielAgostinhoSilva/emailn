# Testes: `suite.Suite` e `mock`

Os testes do projeto usam o [testify](https://github.com/stretchr/testify):

- `testify/suite` organiza os testes de um tipo em uma struct, com setup e teardown.
- `testify/mock` cria dublês das dependências (ports) para testar casos de uso isolados.

Rodar todos os testes:

```bash
go test ./...
go test -v -cover ./internal/application/...   # verboso, com cobertura
go test ./internal/application/campaign -run 'TestCreateCampaignUseCaseSuite/TestShouldCreate'  # um teste só
```

## Convenções

| Item | Convenção |
|---|---|
| Arquivo de teste | `<arquivo>_test.go`, no mesmo pacote do código testado |
| Suite | `<Tipo>Suite`, ex.: `CreateCampaignUseCaseSuite` |
| Métodos de teste | Começam com `Test`, ex.: `TestShouldCreateNewValidCampaign` |
| Mock | `<Interface>Mock` em `<interface>_mock_test.go`, ex.: `RepositoryMock` em `repository_mock_test.go` |
| Estrutura do teste | Arrange / Act / Assert, separados por linha em branco |

## `suite.Suite`

Uma suite é uma struct que embute `suite.Suite`. Os métodos que começam com `Test` viram subtestes, e
uma função `TestXxx(t *testing.T)` comum dispara a suite para o `go test`.

```go
type CreateCampaignUseCaseSuite struct {
	suite.Suite
	ctx        context.Context
	repository *RepositoryMock
	useCase    *CreateCampaignUseCase
}

func (s *CreateCampaignUseCaseSuite) SetupTest() {
	s.ctx = context.Background()
	s.repository = new(RepositoryMock)
	useCase, err := NewCreateCampaignUseCase(s.repository)
	s.Require().NoError(err)
	s.useCase = useCase
}

func (s *CreateCampaignUseCaseSuite) TestNewCreateCampaignUseCaseRejectsNilRepository() {
	useCase, err := NewCreateCampaignUseCase(nil)

	s.Nil(useCase)
	s.EqualError(err, "repository is required")
}

// Sem esta função o go test não encontra a suite.
func TestCreateCampaignUseCaseSuite(t *testing.T) {
	suite.Run(t, new(CreateCampaignUseCaseSuite))
}
```

### Ciclo de vida

| Método | Quando roda | Uso típico |
|---|---|---|
| `SetupSuite()` | Uma vez, antes de todos os testes | Abrir conexão com banco, subir container |
| `SetupTest()` | Antes de **cada** teste | Criar mocks e o objeto testado do zero |
| `TearDownTest()` | Depois de **cada** teste | `AssertExpectations` dos mocks, limpar tabelas |
| `TearDownSuite()` | Uma vez, depois de todos | Fechar conexões |

Crie mocks e o objeto testado no `SetupTest`, nunca no `SetupSuite`: assim as expectativas de um
teste não vazam para o próximo.

### `s.X` vs `s.Require().X`

- `s.Equal(...)`, `s.NoError(...)`: registram a falha e **continuam** o teste.
- `s.Require().Equal(...)`, `s.Require().NoError(...)`: registram a falha e **param** o teste.

Use `Require()` quando o resto do teste não faz sentido se a verificação falhar (ex.: checar o erro
antes de usar o resultado, ou `NotNil` antes de acessar um campo), evitando panics por nil.

### Testes em tabela dentro da suite

Para várias entradas com o mesmo formato, use `s.Run` (exemplo em
`internal/domain/campaign/campaign_test.go`):

```go
for _, test := range tests {
	s.Run(test.name, func() {
		campaign, err := NewCampaign(test.campaignName, test.contacts, test.content)
		s.Nil(campaign)
		s.Require().EqualError(err, test.error)
	})
}
```

## `mock`

Mockamos as **interfaces** (ports) das quais o código depende, como `campaign.Repository`. Entidades
e value objects do domínio **não** são mockados: eles são usados de verdade.

### Criando um mock

```go
// internal/application/campaign/repository_mock_test.go
package campaign

// Falha na compilação se o mock deixar de implementar a interface.
var _ campaign.Repository = (*RepositoryMock)(nil)

type RepositoryMock struct {
	mock.Mock
}

func (m *RepositoryMock) Save(ctx context.Context, c *campaign.Campaign) error {
	return m.Called(ctx, c).Error(0)
}
```

`m.Called(...)` registra a chamada e devolve o que foi configurado com `Return`. Para métodos com
retorno além de `error`:

```go
func (m *RepositoryMock) FindByID(ctx context.Context, id string) (*campaign.Campaign, error) {
	args := m.Called(ctx, id)
	c, _ := args.Get(0).(*campaign.Campaign) // type assertion segura: aceita Return(nil, err)
	return c, args.Error(1)
}
```

O mock fica em um arquivo `_test.go`: não entra no binário de produção e pode ser reaproveitado por
todos os testes do mesmo pacote.

### Configurando expectativas

```go
s.repository.
	On("Save", s.ctx, mock.AnythingOfType("*campaign.Campaign")). // método e argumentos esperados
	Return(nil).                                                    // o que devolver
	Once()                                                          // exatamente uma vez
```

Matchers de argumento:

| Matcher | Quando usar |
|---|---|
| valor literal (`s.ctx`, `"id-123"`) | O argumento precisa ser exatamente esse |
| `mock.Anything` | Qualquer valor |
| `mock.AnythingOfType("*campaign.Campaign")` | Qualquer valor desse tipo |
| `mock.MatchedBy(func(c *campaign.Campaign) bool { ... })` | Validar o conteúdo do argumento |

Para capturar o argumento recebido e usá-lo nas asserções, use `Run`:

```go
var saved *campaign.Campaign
s.repository.
	On("Save", s.ctx, mock.MatchedBy(func(c *campaign.Campaign) bool {
		return c.Name().Value() == input.Name
	})).
	Run(func(args mock.Arguments) { saved = args.Get(1).(*campaign.Campaign) }).
	Return(nil).
	Once()

output, err := s.useCase.Execute(s.ctx, input)

s.Require().NoError(err)
s.Equal(saved.Id().Value(), output.ID)
```

Para simular falha da dependência, devolva um erro e confira que ele foi propagado:

```go
repositoryErr := errors.New("database unavailable")
s.repository.On("Save", s.ctx, mock.Anything).Return(repositoryErr).Once()

_, err := s.useCase.Execute(s.ctx, s.validInput())

s.Require().ErrorIs(err, repositoryErr)
```

### Verificando as chamadas

- `AssertExpectations(t)`: falha se alguma expectativa configurada com `On` não foi chamada.
  Coloque no `TearDownTest` para valer em todos os testes da suite.
- `AssertNotCalled(t, "Save", mock.Anything, mock.Anything)`: garante que o método **não** foi
  chamado (ex.: input inválido não deve chegar ao repositório).
- `AssertNumberOfCalls(t, "Save", 2)`: confere a quantidade exata de chamadas.

Uma chamada sem expectativa configurada faz o mock entrar em panic, então todo método que o
código testado vai chamar precisa de um `On`.

## Exemplo completo

`internal/application/campaign/create_campaign_usecase_test.go` cobre os cenários de um caso de uso:

1. Caminho feliz: a dependência é chamada com os dados corretos e o retorno está certo.
2. Input inválido: o erro é devolvido e a dependência não é chamada.
3. Falha da dependência: o erro é propagado com contexto.
4. Construtor: rejeita dependências `nil`.
