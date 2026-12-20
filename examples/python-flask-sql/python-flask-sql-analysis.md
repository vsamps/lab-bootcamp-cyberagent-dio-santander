# Análise de Vulnerabilidade — `python-flask-sql.py`

**Data:** 2026-12-19  
**Alvo analisado:** [`python-flask-sql.py`](./python-flask-sql.py)  
**Versão corrigida:** [`python-flask-sql-fixed.py`](./python-flask-sql-fixed.py)

---

## 1. Resumo e conclusão

- **Achado principal:** Falha confirmada de **SQL Injection** na construção da consulta de autenticação em [`python-flask-sql.py`](./python-flask-sql.py) (linhas 20–25), acompanhada de fraquezas secundárias confirmadas no código (credencial fixa em texto claro, registro de credenciais em log de depuração e `debug=True` ativo).
- **Status:** **Confirmado** na análise estática do código-fonte.
- **Confiança da avaliação:** **Alta** quanto à existência das fraquezas no código; **Média** quanto ao risco real em execução, pois faltam informações sobre exposição de rede/proxy e uso real do sistema.
- **Severidade/risco e prioridade (provisórios):** Severidade técnica **Alta** para a falha de injeção SQL; risco contextual **Médio** em laboratório isolado (`127.0.0.1`), subindo para **Crítico/Alto** caso seja exposta em rede.

---

## 2. Contexto e escopo

- **Ativo e componente:** Aplicação web mínima em Python utilizando **Flask** e banco local **SQLite** (`laboratorio.db`), definida em [`python-flask-sql.py`](./python-flask-sql.py) (linhas 1–33).
- **Ambiente e exposição observada:** Pelo nome do banco (`laboratorio.db`) e pelo *binding* em `host="127.0.0.1"` (linha 33), trata-se de um ambiente de **laboratório local**, acessível apenas pela própria máquina — salvo se houver um proxy reverso ou publicação em rede.
- **Dados e usuários afetados:** Tabela `users` com colunas `id`, `username` e `password` (linha 8), contendo inicialmente a conta administrativa `admin` com senha fixa no código.
- **Escopo e limitações:** Análise estática exclusiva do código-fonte fornecido, sem execução de testes ativos.

---

## 3. Evidências e descrição do achado

**Observado diretamente no código:**

1. **Interpolação direta na consulta SQL (linhas 17–25):**
   - Os campos `username` e `password` recebidos via `POST` (`request.form["username"]` e `request.form["password"]`) são inseridos diretamente em uma *f-string* SQL (`query = f"SELECT * FROM users WHERE username='{username}' AND password='{password}'"`) sem parametrização e executados por `cursor.execute(query)`.
2. **Credencial fixa e armazenada em texto claro (linha 9):**
   - A função `init_db()` insere o usuário `admin` com senha fixa (*hardcoded*) diretamente no código-fonte e gravada sem *hash* criptográfico na tabela `users`.
3. **Exposição de dados sensíveis em log/console (linha 21):**
   - `print(f"[DEBUG] Query executada: {query}")` imprime a consulta completa na saída padrão, expondo o nome de usuário e a senha enviada em texto claro.
4. **Modo de depuração ativo (linha 33):**
   - `app.run(debug=True, host="127.0.0.1")` habilita o modo *debug* do Flask/Werkzeug, que exibe *stack traces* detalhados e console interativo de depuração em caso de erro não tratado.

**Aspectos que não configuram falha neste trecho:**

- **Template Jinja2 (linha 30):** `render_template_string(..., msg=msg)` passa `msg` como variável de contexto (`{{ msg }}`) em vez de concatenar na string do template. Com o *auto-escaping* padrão do Flask para HTML, esse ponto não sofre de SSTI (*Server-Side Template Injection*) nem de XSS direto via `msg`.
- **Chamada única no SQLite (linha 25):** `cursor.execute()` do módulo `sqlite3` aceita apenas uma instrução SQL por chamada (ao contrário de `executescript()`), o que limita o encadeamento de instruções arbitrárias, mas **não impede** a manipulação da lógica da cláusula `WHERE` no `SELECT`.

**O que falta confirmar:**

- Se a aplicação opera estritamente em `127.0.0.1` para estudo ou se há algum servidor/proxy expondo a porta para a rede.
- Versões exatas do Python e do Flask instaladas no ambiente.

---

## 4. Classificação técnica (CWE, CVE, CVSS e MITRE ATT&CK)

- **CWE:**
  - **Principal:** **CWE-89 — Improper Neutralization of Special Elements used in an SQL Command ('SQL Injection')** ([MITRE CWE-89](https://cwe.mitre.org/data/definitions/89.html)).
  - **Secundárias:** **CWE-256 — Plaintext Storage of a Password** ([MITRE CWE-256](https://cwe.mitre.org/data/definitions/256.html)), **CWE-798 — Use of Hard-coded Credentials** ([MITRE CWE-798](https://cwe.mitre.org/data/definitions/798.html)), **CWE-532 — Insertion of Sensitive Information into Log File** ([MITRE CWE-532](https://cwe.mitre.org/data/definitions/532.html)) e **CWE-489 — Active Debug Code** ([MITRE CWE-489](https://cwe.mitre.org/data/definitions/489.html)).
- **CVE:** **Não aplicável (código próprio/sem CVE pública)** — identificadores CVE aplicam-se a vulnerabilidades divulgadas em produtos ou bibliotecas específicas de terceiros; em código próprio, a fraqueza estrutural é classificada pela CWE.
- **CVSS v3.1 (vetor preliminar educacional para `CWE-89`):**
  - **Vetor preliminar:** `CVSS:3.1/AV:[L ou N]/AC:L/PR:N/UI:N/S:U/C:H/I:L/A:N` *(pontuação numérica não atribuída porque `AV` e o impacto completo dependem da implantação).*
  - **Métricas observadas no código:** baixa complexidade (`AC:L`), sem privilégio prévio (`PR:N`), sem interação de outro usuário (`UI:N`), escopo inalterado (`S:U`), alto impacto em confidencialidade por contorno de autenticação (`C:H`) e impacto reduzido em integridade/disponibilidade na rota isolada (`I:L/A:N`).
  - **Métrica pendente de confirmação:** vetor de acesso — `AV:L` (Local) se restrito a `127.0.0.1`, ou `AV:N` (Network) se exposto em rede ou atrás de proxy reverso.
- **MITRE ATT&CK:**
  - **Tática:** `TA0001 — Initial Access` ([attack.mitre.org](https://attack.mitre.org/tactics/TA0001/))
  - **Técnicas:** `T1190 — Exploit Public-Facing Application` ([attack.mitre.org](https://attack.mitre.org/techniques/T1190/)) e relação indireta com `T1078 — Valid Accounts` ([attack.mitre.org](https://attack.mitre.org/techniques/T1078/)) pelo contorno ou comprometimento da conta `admin`.
  - **Relação defensiva:** Descreve o abuso de entrada não parametrizada na interface web para contornar a autenticação; na defesa, sinais úteis incluem logs de acesso HTTP com parâmetros anômalos, sequência de falhas seguida de login bem-sucedido e erros `sqlite3.OperationalError`.

---

## 5. Cenário de risco

Em uma consulta segura, o banco de dados separa o comando SQL dos valores informados pelo usuário. Ao montar a query com *f-string*, caracteres especiais presentes na entrada podem encerrar o contexto de texto e alterar a lógica da cláusula `WHERE`. Como resultado, a verificação de senha perde eficácia: qualquer condição avaliada como verdadeira retorna um registro em `cursor.fetchone()` e exibe `"Bem-vindo, ...!"` (linha 29). Além disso, entradas que quebrem a sintaxe SQL com `debug=True` geram exceções expostas pelo depurador do Flask/Werkzeug.

---

## 6. Impacto

- **Confidencialidade:** **Alto (plausível)** — contorno da tela de login para assumir a identidade de contas cadastradas (como `admin`), somado à exposição de senhas em texto claro no código, no banco `laboratorio.db` e nos logs de console.
- **Integridade:** **Baixo a Médio (plausível)** — a rota `login()` isolada não executa escrita nem múltiplas instruções via `cursor.execute()`, mas o contorno de autenticação em uma aplicação real permitiria ações administrativas não autorizadas.
- **Disponibilidade:** **Baixo** — erros de sintaxe podem gerar respostas HTTP 500 (`sqlite3.OperationalError`), sem derrubar o processo continuamente.
- **Alcance e negócio:** Restrito ao ambiente local enquanto em laboratório (`127.0.0.1`); em produção, violaria controles essenciais de acesso e proteção de credenciais (com risco regulatório sob a **LGPD** caso houvesse dados pessoais).

---

## 7. Probabilidade

- **Classificação contextual:** **Baixa** enquanto permanecer vinculada apenas a `127.0.0.1` em máquina isolada; **Alta** se exposta à rede ou internet (por `0.0.0.0` ou proxy reverso), pois a falha está na página inicial (`/`), não exige autenticação prévia e não possui controles compensatórios.
- *Observação:* Trata-se de uma estimativa qualitativa baseada no código, não de probabilidade estatística.

---

## 8. Severidade, risco e prioridade

- **Método:** Matriz qualitativa provisória de **Impacto × Probabilidade**.
- **Severidade técnica:** **Alta** (`CWE-89` combinada com `CWE-489`, `CWE-256`, `CWE-798` e `CWE-532`).
- **Risco contextual:** **Médio** em laboratório local isolado (`127.0.0.1`); **Crítico/Alto** em ambiente exposto em rede.
- **Prioridade de correção:**
  1. **Imediata:** Parametrizar a consulta SQL (`CWE-89`) e desativar `debug=True` (`CWE-489`).
  2. **Curto prazo:** Aplicar *hash* de senha, remover credencial fixa do código (`CWE-256`/`CWE-798`) e remover o `print` da query com senha (`CWE-532`).

---

## 9. Correção recomendada e aplicada

As correções abaixo foram implementadas no arquivo [`python-flask-sql-fixed.py`](./python-flask-sql-fixed.py), preservando o original [`python-flask-sql.py`](./python-flask-sql.py):

1. **Contenção (em ambientes compartilhados):**
   - Manter o serviço restrito a `127.0.0.1` e desabilitar `debug=False` até concluir a remediação.
2. **Correção definitiva da causa-raiz:**
   - **Consultas parametrizadas (*Prepared Statements*):** uso de *placeholder* `?` e passagem de `(username,)` como tupla separada em `cursor.execute(...)`.
   - **Armazenamento seguro de senhas:** migração da coluna `password` para `password_hash` usando `generate_password_hash` e `check_password_hash` (`werkzeug.security`), lendo a senha inicial da variável de ambiente `LAB_ADMIN_PASSWORD`.
   - **Higienização de logs e erro uniforme:** remoção do `print` da query SQL, uso de `request.form.get(...)`, mensagem única `"Usuário ou senha inválidos."` e fechamento garantido da conexão SQLite via `contextlib.closing`.
   - **Desativação do modo debug:** `app.run(debug=False, host="127.0.0.1")` protegido por `if __name__ == "__main__":`.
3. **Prevenção de recorrência:**
   - Adoção de análise estática (SAST, como `bandit` ou `semgrep`) em revisão de código para bloquear interpolação de strings em consultas SQL e credenciais fixas.

---

## 10. Validação e risco residual

- **Verificação segura recomendada (em ambiente local autorizado):**

```bash
LAB_DB_PATH="laboratorio_fixed.db" LAB_ADMIN_PASSWORD="defina_uma_senha_forte_de_lab" python3 examples/python-flask-sql/python-flask-sql-fixed.py
```

- **Resultado esperado:**
  - Login com `admin` e a senha definida em `LAB_ADMIN_PASSWORD` retorna `"Bem-vindo, admin!"`.
  - Login com senha incorreta ou com caracteres especiais (como aspas simples) retorna `"Usuário ou senha inválidos."` sem erro HTTP 500 nem exposição de *traceback*.
- **Nota de ambiente:** A execução de `python3` não estava autorizada nas regras de comando do ambiente em que esta análise foi feita; portanto, a validação em tempo de execução deve ser executada localmente pela pessoa responsável.
- **Risco residual:** Por ser uma aplicação didática mínima, o código corrigido ainda não implementa sessão autenticada (`flask.session`), proteção CSRF no formulário nem limite de tentativas (*rate limiting*), controles recomendados antes de qualquer uso real.

---

## 11. Principal lição técnica

A raiz do **SQL Injection (`CWE-89`)** está em misturar **código** (sintaxe SQL) e **dados** (entrada do usuário) na mesma string. Consultas parametrizadas resolvem a causa estrutural porque o banco de dados trata os parâmetros exclusivamente como valores literais, enquanto *hashing* de senhas, remoção de segredos do código, logs higienizados e `debug=False` atuam em defesa em profundidade para conter falhas de exposição caso uma camada falhe.
