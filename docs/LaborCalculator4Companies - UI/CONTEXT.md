# LaborCalculator4Companies — UI

Vocabulário do contexto de interface da calculadora trabalhista, responsável
por apresentar e editar empresas, funcionários e seus recibos.

## Telas

**Cadastro de empresa**:
O fluxo de entrada dos dados de uma nova empresa, iniciado pela ação de
adicionar empresa e concluído antes da abertura da tela de informações da
empresa.
_Evitar_: edição de empresa

**Cadastro de funcionário**:
O fluxo de entrada dos dados de um novo funcionário dentro de uma empresa já
selecionada, concluído antes da abertura da tela de informações do funcionário.
_Evitar_: funcionário sem empresa

**Tela 1.1 — informações da empresa**:
A composição de interface que apresenta os dados de uma empresa e a sua lista
de funcionários. Preserva responsabilidades e fluxo próprios, mesmo usando
componentes visuais compartilhados.
_Evitar_: tela genérica de entidade

**Tela 1.2 — informações do funcionário**:
A composição de interface que apresenta os dados de um funcionário e a sua
lista de recibos. Preserva responsabilidades e fluxo próprios, mesmo usando
componentes visuais compartilhados.
_Evitar_: tela genérica de entidade

**Componente visual reutilizável**:
Um bloco pequeno e semântico de apresentação ou interação, usado por mais de
uma tela sem assumir o fluxo completo de empresa ou funcionário.
_Evitar_: componente de tela configurável

## Dados de negócio

**Dados trabalhistas**:
Informações profissionais e contratuais além da identificação básica de
empresa e funcionário, previstas como uma evolução futura do cadastro.
_Evitar_: campos extras do cadastro atual

**CNPJ normalizado**:
O identificador fiscal considerado pela regra de unicidade após remover sua
formatação de apresentação, embora continue formatado na interface.
_Evitar_: CNPJ textual sem normalização

**Registro de funcionário**:
O cadastro básico de uma pessoa associado a uma empresa, sem representar ainda
um vínculo empregatício ativo, inativo ou seu histórico de contratação.
_Evitar_: contrato de trabalho, funcionário ativo

**Recontratação**:
Situação futura em que um novo registro pode reutilizar o CPF de uma pessoa que
já foi cadastrada anteriormente, sem que o sistema atual diferencie seus
vínculos empregatícios.
_Evitar_: CPF duplicado inválido

**Exclusão protegida**:
Remoção de uma entidade condicionada à ausência de entidades dependentes: uma
empresa não pode ter funcionários e um funcionário não pode ter recibos.
_Evitar_: exclusão em cascata implícita

## Navegação

**Router externo**:
O navegador entre telas de agregação da aplicação, como a mainpage, login ou
visualizações em tela cheia. Ele não navega entre os conteúdos de trabalho da
mainpage.
_Evitar_: router da homepage

**Router interno**:
O navegador persistente do conteúdo central da mainpage. Ele contém as telas
de trabalho, incluindo as telas 1.1 de empresa e 1.2 de funcionário, sem
desmontar a sidebar.
_Evitar_: router global

**Parâmetro de rota de cadastro**:
Uma rota de cadastro transporta somente o identificador necessário para
estabelecer o contexto: a empresa não precisa de parâmetros e o funcionário
recebe apenas `CompanyID`. Informações de apresentação são consultadas pela
página.
_Evitar_: nome ou entidade mutável dentro do histórico

## Estados de apresentação

**Estado vazio**:
Uma apresentação normal de uma lista sem entidades associadas, como uma
empresa sem funcionários ou um funcionário sem recibos. Não representa uma
falha do sistema. A mensagem ocupa uma única linha dentro do mesmo painel,
com cabeçalho, legenda, moldura e coluna de ações preservados; quando a lista
de recibos está vazia, os ícones de ação da linha não são exibidos.
_Evitar_: erro de lista vazia

**Erro recuperável de tela**:
Uma falha real ao carregar ou consultar dados para uma tela do workspace. A
tela explica a falha e permite retornar pelo histórico do router interno.
_Evitar_: estado vazio

**Validação de preenchimento**:
O feedback sobre um valor inválido ou obrigatório em um formulário. É exibido
no contexto do campo correspondente, com uma mensagem amigável e orientada à
correção, e não altera a navegação atual.
_Evitar_: erro recuperável de tela, pop-up de erro

**Toast de feedback**:
Notificação transitória para sucesso, erro ou andamento de uma ação. É exibida
sobre o elemento hospedeiro, centralizada horizontalmente e com uma margem
inferior fixa, subindo e descendo verticalmente com animação. Usa fundo sólido
de cor forte, sem borda, com ícone e texto brancos alinhados verticalmente ao
centro. Desaparece automaticamente sem alterar o layout persistente da página.
_Evitar_: mensagem de status fixa no rodapé

## Edição e persistência

**Sessão de edição**:
O estado de alteração pendente da tela atual. Clicar em um campo inicia o modo
`Entry` para todos os campos de negócio editáveis, mas a sessão só é ativada
quando algum valor diverge do snapshot original.

**Campo editável inline**:
Um campo que alterna entre label de visualização e `Entry`, preservando um
snapshot do valor original para cancelamento. Códigos identificadores não
fazem parte dos campos editáveis de empresa ou funcionário.

**Alteração não salva**:
Um valor de campo que diverge do snapshot original. `GRAVAR` e `CANCELAR`
ficam habilitados somente nesse estado; retornar ao valor original encerra a
alteração pendente e não bloqueia a navegação.

**Guarda de navegação**:
O mecanismo do router interno que apresenta o diálogo de alterações não
salvas. `Voltar à edição` preserva os valores; `Continuar` executa o
cancelamento da sessão antes de navegar.

**Reload da lista de empresas**:
Após a persistência de uma empresa, o componente de lista atualmente montado
na sidebar repete a consulta em uma goroutine e aplica o resultado na UI
thread, mantendo o nome atualizado sem reconstruir a MainPage.

**Cadastro persistido**:
O use case de criação retorna a entidade com o identificador gerado. A página
encerra a sessão de edição, atualiza a lista contextual e substitui o
formulário pela tela de informações da entidade criada.
_Evitar_: retornar a um formulário concluído no histórico

**Documento formatado**:
CPF e CNPJ são formatados progressivamente nos campos da interface, mas são
convertidos para somente dígitos antes de formar o comando de aplicação.
_Evitar_: persistir a máscara de apresentação

**Reload da lista de funcionários**:
Após o cadastro de um funcionário, o componente de funcionários da Tela 1.1
repete a consulta filtrada pelo `CompanyID` e atualiza a view preservada no
histórico do router interno.

**Exclusão protegida na interface**:
Empresas, funcionários e recibos possuem ação explícita com ícone de lixeira,
confirmação antes da remoção e feedback no próprio fluxo. A empresa bloqueia a
remoção enquanto possuir funcionários; o funcionário bloqueia a remoção
enquanto possuir recibos. Uma remoção permitida exibe confirmação de sucesso
em toast persistente e retorna imediatamente à tela anterior.
_Evitar_: exclusão silenciosa, exclusão em cascata
