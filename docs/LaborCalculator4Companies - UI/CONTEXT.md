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

**Tela de criação de recibo**:
O fluxo de entrada de um novo recibo pertencente ao funcionário selecionado,
aberto pelo contexto da lista de recibos e concluído antes de retornar ao
funcionário.
_Evitar_: criação de recibo fora do funcionário

**Tela de visualização de recibo**:
A composição que apresenta o PDF de um recibo persistido para consulta, aberta
pela ação de visualizar na lista da Tela 1.2 e sem iniciar uma sessão de
edição.
_Evitar_: detalhe editável por padrão

**Visualização PDF do recibo**:
A representação documental do recibo usada na consulta, distinta do
formulário de criação e da tela de edição. Ao visualizar, o sistema gera o PDF
temporário e o abre no leitor padrão do sistema operacional. O fluxo de
visualização não controla a ação `Salvar como` do leitor externo.
_Evitar_: detalhes do recibo como formulário

**Documento exportável do recibo**:
Saída editável do recibo em formato compatível com editores de texto, além da
visualização PDF, com tamanho de página A4.
_Evitar_: exportação como imagem

A saída editável desse documento é obrigatoriamente `.docx`.

**Exportação de recibo**:
A ação própria da lista de recibos que oferece ao usuário a escolha entre
gerar o documento em PDF ou em DOCX e, depois da escolha, abre um diálogo da
aplicação para definir o local e o nome do arquivo.
O nome inicial sugerido no diálogo é `Recibo`, com a extensão correspondente ao
formato escolhido; o usuário pode alterá-lo.
_Evitar_: exportações separadas e redundantes na lista

**Tela de edição de recibo**:
A composição que apresenta um recibo persistido com seus campos editáveis,
aberta pela ação de editar na lista da Tela 1.2 e protegida pela guarda de
navegação enquanto houver alteração não salva.
_Evitar_: edição inline na lista

**Componente visual reutilizável**:
Um bloco pequeno e semântico de apresentação ou interação, usado por mais de
uma tela sem assumir o fluxo completo de empresa ou funcionário.
_Evitar_: componente de tela configurável

## Dados de negócio

**Recibo**:
O documento persistido pertencente a um funcionário, formado por uma
descrição-resumo e uma sequência de itens com valores classificados como
provento, desconto ou informativo. A descrição-resumo é opcional; quando não
informada, o recibo recebe um nome automático no padrão
`Recibo-<DD/MM/AAAA>-<HH:MM:SS>`, usando a data e hora do sistema no momento do salvamento. Um
recibo válido possui pelo menos um item e guarda os dados trabalhistas usados
naquele documento. Os dados de identificação exibidos no cabeçalho também são
preservados como uma fotografia do documento no salvamento. As datas de início
e fim do vínculo são opcionais enquanto não houver distinção entre recibo
mensal e recibo rescisório. Cidade e UF também pertencem à fotografia do
documento, inicialmente preenchidas pela configuração padrão da aplicação.
A data exibida na assinatura é escolhida pelo usuário e também é preservada
na fotografia do recibo; o campo começa com a data atual do sistema e permanece
editável.
_Evitar_: recibo sem funcionário

**Nome automático de recibo**:
Identificação de apresentação gerada quando o usuário não informa a
descrição-resumo, usando a data e hora do sistema no momento do salvamento no
formato `Recibo-<DD/MM/AAAA>-<HH:MM:SS>`. Nomes gerados podem se repetir quando
salvamentos ocorrerem no mesmo segundo; o código do recibo permanece a
identificação única.
_Evitar_: descrição obrigatória do recibo

**Item de recibo**:
Uma linha do recibo composta por descrição obrigatória, valor decimal e tipo de
valor; seus dados podem ser incluídos, alterados ou removidos nas telas de
criação e edição. No CRUD manual, qualquer valor decimal válido é aceito,
inclusive zero e valores negativos; somente entradas que não possam ser
convertidas geram validação no campo. A exceção é o tipo `Desconto`, cujo valor
deve ser zero ou positivo. O tipo começa pré-selecionado como
`Provento`, mas pode ser trocado livremente para `Desconto` ou `Informativo`.
As linhas preservam sua ordem e essa ordem pode ser alterada pelo usuário.
A reordenação usa ações explícitas para mover uma linha para cima ou para
baixo. No documento, o total é calculado como a soma dos proventos, menos a
soma dos descontos, mais a soma dos informativos. Os valores são apresentados
no padrão monetário brasileiro, com `R$`, separador de milhar e duas casas
decimais. As seções `PROVENTOS`, `DESCONTOS` e `INFORMATIVOS` permanecem
visíveis mesmo quando não possuem itens.
No documento, os itens são agrupados nessas três seções e preservam sua ordem
dentro da seção correspondente.
Quando houver mais de uma página, o fundo, o cabeçalho e o rodapé são
repetidos em todas elas, assim como a assinatura do funcionário.
O `TOTAL` aparece somente na última página, após todos os itens.
Se uma seção continuar em outra página, seu título é repetido antes das linhas
continuadas.
_Evitar_: cálculo trabalhista

**Dados trabalhistas**:
Informações profissionais e contratuais além da identificação básica de
empresa e funcionário, necessárias para preencher os recibos, incluindo pelo
menos cargo, uma lista de salários e datas de início e fim do vínculo. Esses
dados podem variar de um recibo para outro do mesmo funcionário. Na tela, a
identidade é pré-preenchida e somente leitura; os dados trabalhistas são
editáveis para aquela emissão.
_Evitar_: campos extras sem finalidade trabalhista

**Histórico salarial do recibo**:
Lista estruturada de salários que compõe os dados trabalhistas específicos de
uma emissão de recibo; cada entrada contém um valor e sua data de início de
vigência. O valor de cada entrada deve ser maior que zero, e a lista deve
conter pelo menos uma entrada válida.
_Evitar_: salários como texto livre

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
