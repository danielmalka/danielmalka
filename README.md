<!-- Hand-written Markdown. Generated: profile/{header,btn-*,title-*,opensource-*,langs,heatmap,heatmap-3d}.svg (edit profile/content.yaml) and the POSTS block below. Run: cd gen && go run . -->
<p align="center">
  <img src="profile/header.svg" alt="Daniel Lemos &quot;Malka&quot; · Staff Software Engineer. Liderança técnica hands-on · sistemas de missão crítica · IA com evidência" width="100%">
</p>

<p align="center">
  <a href="https://www.linkedin.com/in/contatolemos"><img src="profile/btn-linkedin.svg" alt="LinkedIn" height="56"></a>
  <a href="https://danlemos.com.br/"><img src="profile/btn-site.svg" alt="danlemos.com.br" height="56"></a>
  <a href="mailto:contato@danlemos.com.br"><img src="profile/btn-email.svg" alt="contato@danlemos.com.br" height="56"></a>
  <a href="https://danlemos.com.br/assets/download/manager.pdf"><img src="profile/btn-curriculo.svg" alt="Baixar currículo" height="56"></a>
</p>

### <img src="profile/title-sobre.svg" alt="01 / Sobre" width="100%">

Engenheiro de software há 15 anos, a maior parte em sistemas de missão crítica, onde erro vira prejuízo. Lidero facilitando: tiro atrito do caminho do time, entro na arquitetura quando o risco é alto e traduzo o técnico para o negócio. Escrevo Go no dia a dia e uso agentes de IA no ciclo de desenvolvimento com medição e revisão, não com demo. Meu foco agora é crescer para gestão.

### <img src="profile/title-decido.svg" alt="02 / Como decido" width="100%">

- **Arquitetura: padrão primeiro.** Sistemas de alta escala repetem uns 8 padrões; decido pelo gargalo, não pela moda. [System Design na Prática: os 8 padrões](https://danlemos.com.br/blog/system-design-na-pratica-os-8-padroes)
- **Pessoas: alinhar em voz alta.** Se os dois saem aliviados do 1:1 e a sprint mostra o descompasso, faltou alinhamento. [Alinhamento fantasma no 1:1](https://danlemos.com.br/blog/alinhamento-fantasma-no-1-1)
- **IA: quem assina o commit é você.** Com agentes, a fila de review vira o gargalo: worktree, revisor fresco e política escrita. [Quem assina o commit continua sendo você](https://danlemos.com.br/blog/quem-assina-o-commit-continua-sendo-voce)

### <img src="profile/title-lideranca.svg" alt="03 / Liderança" width="100%">

| **Resultado de negócio** | **Entrega segura** | **Time e métricas** |
| --- | --- | --- |
| No PicPay, como Tech Manager, liderei a evolução do motor de cashback com clusterização, em parceria com Produto e Dados. O resultado foi +7,5% de receita líquida na área de Afiliados. | Lotes de ~10 milhões de linhas caíram de ~2 h para ~15 min com Go e Postgres. O rollout foi gradual com feature flags, de 5% a 100%, com rollback seguro. | Meço o time em três camadas: negócio, entrega (DORA) e pessoas. Formo gente com Dojo de Go, onboarding e 1:1s, para o time andar sem mim no caminho crítico. |

### <img src="profile/title-opensource.svg" alt="04 / Open source" width="100%">

Mantenho ferramentas abertas porque elas nascem do meu próprio fluxo de trabalho com agentes.

<a href="https://github.com/danielmalka/dev-harness"><img src="profile/opensource-devharness.svg" alt="dev-harness. Kit de desenvolvimento assistido por IA para o Claude Code: coordenador, agentes especialistas, skills e fluxo de PRD e tickets, com gates de revisão e um painel local. Cada fatia só avança com evidência de que foi verificada." width="100%"></a>

- Instala como plugin do Claude Code e leva um pedido da ideia à entrega, com coordenador, agentes especialistas e comandos `/dh:*`.
- Encadeia descoberta, plano, build, revisão e verificação com `/dh:auto`.
- Grava memória, PRDs, ADRs e tarefas em `.harness/` no próprio repositório.

[Repositório](https://github.com/danielmalka/dev-harness) · [Releases](https://github.com/danielmalka/dev-harness/releases) · [Tutorial](https://github.com/danielmalka/dev-harness/blob/main/docs/tutorial.html) · [Changelog](https://github.com/danielmalka/dev-harness/blob/main/CHANGELOG.md)

<a href="https://github.com/danielmalka/palco"><img src="profile/opensource-palco.svg" alt="Palco. Um terminal para conduzir várias sessões de CLIs de agente numa janela só. As sessões continuam vivas quando a janela fecha, e ele mostra o que cada agente quer rodar antes de você aprovar." width="100%"></a>

<img src="profile/palco-tela-dividida.png" alt="Tela do Palco dividida, com duas sessões de agente lado a lado" width="100%">

- Um card por sessão, com o estado, o modelo, o contexto e as tarefas que a CLI informa.
- Claude Code, Codex, OpenCode, Pi, Antigravity ou um shell.
- Binário único em Go para Linux e WSL, licença MIT.

[Repositório](https://github.com/danielmalka/palco) · [Release](https://github.com/danielmalka/palco/releases/latest) · [Como contribuir](https://github.com/danielmalka/palco/blob/main/CONTRIBUTING.md)

### <img src="profile/title-projeto.svg" alt="05 / Projeto próprio" width="100%">

Sou o criador e dono do [CateAqui](https://cateaqui.com.br), site de ofertas da Amazon, Mercado Livre e Shopee com curadoria diária. Tem links de afiliado. Está em produção, feito em Go e Next.js.

### <img src="profile/title-escrevendo.svg" alt="06 / Escrevendo" width="100%">

Escrevo sobre arquitetura, liderança e IA aplicada. Os cinco textos mais recentes:

<!-- POSTS:START -->
- [A mesma frase muda de peso quando você troca de cadeira](https://danlemos.com.br/blog/comunicacao-nas-tres-cadeiras): Atuei como dev, manager e especialista nos últimos anos. Veja o que muda na comunicação em cada cadeira, que hábito quebra na troca e quando falar menos.
- [O revisor da Alibaba aponta menos e acerta mais](https://danlemos.com.br/blog/open-code-review-alibaba): A Alibaba abriu o revisor de código que usa pipeline determinístico mais agente. No benchmark da própria empresa: 33,9% de precisão contra 7,2% do Claude Code.
- [Padrão 8: Rate Limiting](https://danlemos.com.br/blog/rate-limiting): Token bucket, sliding window e estado compartilhado no Redis: como limitar requisições de verdade, sem o limiter de mentira que cada réplica conta sozinha.
- [Padrão 7: Multi-step Processes](https://danlemos.com.br/blog/multi-step-processes): Cobrou o cliente e o passo seguinte falhou? Saga e workflow engines para coordenar processos distribuídos que precisam desfazer o que já foi feito, na ordem…
- [Padrão 6: Contention](https://danlemos.com.br/blog/contention): Quando dois clientes compram o mesmo último ingresso: pessimistic locking, optimistic concurrency e reservas para fechar a fresta entre ler e gravar, sem vender…
<!-- POSTS:END -->

Todos os textos em [danlemos.com.br/blog/postagens](https://danlemos.com.br/blog/postagens)

### <img src="profile/title-stack.svg" alt="07 / Stack" width="100%">

**Linguagens**<br>
<kbd>Elixir</kbd> <kbd>Go</kbd> <kbd>Kotlin</kbd> <kbd>PHP</kbd> <kbd>Python</kbd> <kbd>SQL</kbd> <kbd>TypeScript</kbd>

**Backend e dados**<br>
<kbd>Postgres</kbd> <kbd>MySQL</kbd> <kbd>Redis</kbd> <kbd>Kafka</kbd> <kbd>MongoDB</kbd>

**Infra e cloud**<br>
<kbd>AWS</kbd> <kbd>GCP</kbd> <kbd>Docker</kbd> <kbd>Kubernetes</kbd>

**Ferramentas**<br>
<kbd>Git</kbd> <kbd>GitHub Actions</kbd> <kbd>WSL</kbd> <kbd>Claude Code</kbd>

### <img src="profile/title-atividade.svg" alt="08 / Atividade" width="100%">

<img src="profile/langs.svg" alt="Linguagens mais usadas nos repositórios públicos" width="100%">

<img src="profile/heatmap.svg" alt="Calendário de contribuições do último ano" width="100%">

<img src="profile/heatmap-3d.svg" alt="Contribuições do último ano em barras 3D" width="100%">

### <img src="profile/title-contato.svg" alt="09 / Fale comigo" width="100%">

- **Gestão / EM:** conversar sobre liderança de engenharia pelo [LinkedIn](https://www.linkedin.com/in/contatolemos)
- **Mentoria:** carreira e backend em Go por [e-mail](mailto:contato@danlemos.com.br?subject=Mentoria)
- **Palestras:** convites para eventos e comunidades por [e-mail](mailto:contato@danlemos.com.br?subject=Palestras)
