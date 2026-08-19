# Toast persistente no workspace

**Status:** Accepted
**Data:** 2026-08-19

## Contexto

Os toasts eram criados dentro das páginas de empresa, funcionário e cadastro.
Esse ownership fazia o feedback ser desmontado junto com a página quando uma
exclusão bem-sucedida navegava imediatamente para outra rota. O sucesso da
exclusão também era apresentado por um diálogo modal, enquanto os demais
feedbacks já usavam o padrão de toast.

## Decisão

- Um único `ToastHost` persistente será montado sobre o conteúdo do
  `workspaceRouter` na `MainPage`.
- As páginas consumirão somente o contrato `ToastPresenter`, sem criar ou
  possuir o host visual.
- Uma exclusão permitida exibirá o sucesso no toast persistente e navegará
  imediatamente para o contexto de destino.
- O diálogo de confirmação anterior à exclusão continua sendo modal; somente o
  diálogo informativo posterior ao sucesso é substituído pelo toast.
- O estado vazio da lista de recibos preservará sua coluna `AÇÕES`, mas não
  exibirá ícones de ação na linha que contém a mensagem de vazio.

## Consequências

- O feedback pode sobreviver à troca de páginas dentro do workspace.
- O host de toast deixa de participar do layout interno de cada página.
- As páginas ficam desacopladas da composição visual do feedback e podem ser
  testadas com um presenter falso ou nulo.
- A lista de recibos precisa alternar a visibilidade e o estado dos botões
  quando uma linha é reutilizada entre o estado vazio e uma linha real.
