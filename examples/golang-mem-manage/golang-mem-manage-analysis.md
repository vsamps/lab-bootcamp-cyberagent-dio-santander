# Análise de Vulnerabilidade — `golang-mem-manage.go`

**Data:** 2026-12-19  
**Alvo analisado:** [`golang-mem-manage.go`](./golang-mem-manage.go)  
**Versão corrigida:** [`golang-mem-manage-fixed.go`](./golang-mem-manage-fixed.go)

---

## 1. Resumo e conclusão

- **Achado:** O código apresenta **crescimento ilimitado de slice global** e **vazamento de goroutines** (*goroutine leak*) em um laço de `1.000.000` de iterações, levando à exaustão progressiva de memória (OOM — *Out of Memory*). **Status: confirmado** na análise estática do código-fonte.
- **Confiança da avaliação:** **Alta** — o comportamento decorre diretamente das instruções observadas nas linhas 8 a 29 de `golang-mem-manage.go`, sem depender de variáveis externas ocultas.
- **Severidade/risco e prioridade (provisórios):** Severidade técnica **Média a Alta** para disponibilidade caso o padrão ocorra em um serviço contínuo; em execução isolada de estudo/CLI, o risco contextual é **Baixo**.

---

## 2. Contexto e escopo

- **Ativo analisado:** Programa Go standalone (`package main`) em [`golang-mem-manage.go`](./golang-mem-manage.go).
- **Ambiente e exposição:** Arquivo localizado em pasta de exemplos (`examples/golang-mem-manage`), sem servidor HTTP, entrada externa de usuário, interface de rede ou dependências de terceiros observadas no código.
- **Limitações de contexto:** Não foi informado se o mesmo padrão aparece em uma aplicação em produção (como um *handler* de API ou *worker*) ou se trata exclusivamente de um caso de laboratório.

---

## 3. Evidências e descrição do achado

Foram observados diretamente dois problemas principais no laço `for i := 0; i < 1_000_000; i++` (linhas 11–29):

1. **Retenção permanente em slice global (linhas 8 e 15):**
   - `var globalCache []byte` é uma variável em nível de pacote, permanecendo alcançável durante toda a vida útil do processo.
   - A cada iteração, `data := make([]byte, 1024)` (1 KB) é copiado para `globalCache` via `globalCache = append(globalCache, data...)`, sem limite de tamanho, expiração (TTL) ou descarte. Ao final de 1 milhão de iterações, acumula ~1 GB de dados vivos, além de realocações temporárias quando a capacidade do array subjacente cresce.
2. **Vazamento de goroutines e retenção de memória (linhas 18–22):**
   - Em cada iteração é criado um canal não bufferizado (`ch := make(chan struct{})`) e iniciada uma goroutine anônima que recebe `data` (`d []byte`) e bloqueia em `<-ch`.
   - Nenhuma instrução envia valor para `ch` nem executa `close(ch)`. Portanto, todas as goroutines iniciadas permanecem bloqueadas indefinidamente.
   - Como goroutines vivas funcionam como raízes para o *Garbage Collector* (GC), nem a stack da goroutine, nem o canal `ch`, nem o slice `d` podem ser liberados enquanto o processo estiver em execução.
3. **Telemetria observada (linhas 24–28):**
   - A cada `100.000` iterações, `runtime.ReadMemStats(&m)` imprime `m.Alloc/1024/1024`, evidenciando o crescimento contínuo da memória alocada.

**Hipótese não confirmada:** O impacto operacional em produção depende de esse mesmo padrão existir em fluxos contínuos ou acionáveis por requisições externas.

---

## 4. Classificação técnica (CWE, CVE, CVSS e MITRE ATT&CK)

- **CWE:**
  - **CWE-401 — Missing Release of Memory after Effective Lifetime** ([MITRE CWE-401](https://cwe.mitre.org/data/definitions/401.html)): retenção perpétua de memória em `globalCache` e nas goroutines bloqueadas que mantêm `d` e suas próprias stacks vivas.
  - **CWE-400 — Uncontrolled Resource Consumption** / **CWE-770 — Allocation of Resources Without Limits or Throttling** ([MITRE CWE-770](https://cwe.mitre.org/data/definitions/770.html)): alocação cumulativa sem teto e criação irrestrita de até `1.000.000` de goroutines sem controle de concorrência.
- **CVE:** **Não aplicável (código próprio/sem CVE pública)** — identificadores CVE aplicam-se a vulnerabilidades públicas específicas em produtos ou bibliotecas de terceiros com versão afetada; em código próprio ou didático, a fraqueza estrutural é classificada via CWE.
- **CVSS v3.1 (vetor preliminar educacional):**
  - Como o arquivo analisado não expõe serviço nem recebe entradas externas, não há pontuação oficial. Para fins educacionais, considerando a hipótese de esse padrão estar exposto em um endpoint de rede:
  - **Vetor preliminar:** `CVSS:3.1/AV:N/AC:L/PR:[pendente]/UI:N/S:U/C:N/I:N/A:H`
  - **Métricas observadas no padrão do código:** sem interação do usuário (`UI:N`), impacto exclusivo em disponibilidade sem exposição ou adulteração de dados (`C:N/I:N/A:H`), baixa complexidade lógica (`AC:L`).
  - **Métricas pendentes de confirmação:** vetor de acesso (`AV:L` no binário isolado vs. `AV:N` em API) e nível de privilégio (`PR`).
- **MITRE ATT&CK:**
  - **Tática:** `TA0040 — Impact` ([attack.mitre.org](https://attack.mitre.org/tactics/TA0040/))
  - **Técnica / Subtécnica:** `T1499 — Endpoint Denial of Service` / `T1499.004 — Application or System Exploitation` ([attack.mitre.org](https://attack.mitre.org/techniques/T1499/))
  - **Relação defensiva:** Caso um padrão com vazamento de memória e goroutines seja acionado em uma aplicação, pode causar indisponibilidade do serviço ou do host por esgotamento de recursos; sinais como crescimento contínuo de `m.Alloc`/RSS, aumento de `runtime.NumGoroutine()` e eventos de `OOMKiller` permitem detecção precoce.

---

## 5. Cenário de risco

Se um padrão equivalente existir em um serviço de longa duração (como um servidor web ou consumidor de filas), cada execução do trecho problemático acumulará memória no heap e goroutines presas em espera infinita, impossibilitando a coleta pelo GC. Ao atingir o limite de memória do container ou do sistema operacional, o processo sofre encerramento abrupto (*OOM kill*), interrompendo a disponibilidade da aplicação (`T1499.004`).

---

## 6. Impacto

- **Confidencialidade:** Nenhum impacto demonstrado no código analisado (não há leitura ou exposição de dados sensíveis ou segredos).
- **Integridade:** Nenhum impacto direto demonstrado sobre dados persistidos; em aplicações reais, quedas abruptas por OOM podem interromper operações em andamento.
- **Disponibilidade:** **Alto** (plausível inclusive em ambiente local restrito em RAM, devido ao acúmulo combinado de ~1 GB em `globalCache` e até `1.000.000` de goroutines bloqueadas retendo buffers).
- **Alcance e negócio:** Limitado ao processo em execução no laboratório; em produção, afetaria toda a instância do serviço e potencialmente serviços vizinhos sem isolamento de cgroups.

---

## 7. Probabilidade

- **Classificação:** **Alta (na execução direta do binário atual)** / **Não determinada (em ambiente real, por ausência de contexto de exposição)**.
- **Justificativa:** O consumo descontrolado é determinístico durante o laço `for`, sem pré-condições externas ou autenticação. Em ambiente real, entretanto, a probabilidade de abuso depende de o código estar exposto em um caminho acionável por usuários ou eventos externos.

---

## 8. Severidade, risco e prioridade

- **Método:** Matriz qualitativa provisória de **Impacto (Disponibilidade) × Probabilidade (Contextual)**.
- **Severidade técnica:** **Alta** quanto à natureza determinística do vazamento duplo de memória e goroutines.
- **Risco contextual:** **Baixo** tratando-se de exercício isolado em laboratório; **Alto** caso exista padrão equivalente em serviço produtivo exposto.
- **Prioridade:** **Média/Baixa** para este estudo isolado; **Alta** se houver código semelhante em produção.

---

## 9. Correção recomendada e aplicada

As correções abaixo foram implementadas na versão [`golang-mem-manage-fixed.go`](./golang-mem-manage-fixed.go), preservando o arquivo original:

1. **Contenção (quando aplicável a serviços reais):**
   - Configurar limites explícitos de memória em containers (`cgroups`) e alertas em telemetria de heap e contagem de goroutines antes de atingir OOM.
2. **Correção definitiva da causa-raiz:**
   - **Cache com teto fixo (`boundedCache`):** substituição do slice global ilimitado por estrutura protegida por `sync.Mutex` com capacidade máxima fixa (`maxCacheBytes = 1 MB`), descartando os bytes mais antigos ao atingir o limite.
   - **Pool fixo de trabalhadores (`startWorkerPool`):** substituição da criação de 1 milhão de goroutines sem saída por um *worker pool* fixo (`workerCount = 4`) consumindo de um canal bufferizado (`jobs`), com encerramento controlado via `context.Context`, `close(jobs)` e `sync.WaitGroup`.
3. **Prevenção de recorrência:**
   - Monitoramento de `runtime.NumGoroutine()` e `runtime.MemStats`, uso de `pprof` em testes de carga, análise estática (`golangci-lint`) e testes automatizados de vazamento de goroutines (ex.: `goleak`).

---

## 10. Validação e risco residual

- **Verificação segura recomendada (em ambiente autorizado com Go instalado):**

```bash
go run examples/golang-mem-manage/golang-mem-manage-fixed.go
```

- **Resultado esperado:** Uso de memória estabilizado em poucos MB durante todas as iterações e contagem de goroutines constante em torno de `5` (`main` + `4` workers) durante o laço, retornando a `1` na mensagem final após `close(jobs)`, `wg.Wait()` e `runtime.GC()`.
- **Nota de ambiente:** No ambiente em que esta análise foi realizada, o compilador `go` não estava instalado, portanto o código corrigido ainda não foi compilado ou executado localmente.
- **Risco residual:** Mesmo com limites fixos de cache e concorrência, serviços reais ainda exigem dimensionamento adequado (*capacity planning*) e limites do sistema operacional para lidar com picos legítimos de carga.

---

## 11. Principal lição técnica

Linguagens com *Garbage Collector* não impedem vazamentos de memória: o coletor só libera objetos que não são mais alcançáveis. Variáveis globais em crescimento contínuo e goroutines bloqueadas indefinidamente em canais mantêm referências vivas, impedindo a liberação dos dados e podendo levar o sistema à exaustão de disponibilidade (`CWE-401`, `CWE-770`, `T1499.004`).
