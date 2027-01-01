import type { Topic } from './types'

/** Textos da área com login. `roles` e `feature` escondem o que a pessoa não pode fazer. */
export const PANEL_TOPICS = {
  // ---- Navegação ----
  'shell.menu': {
    title: 'O menu',
    lines: [
      { text: 'Empresas: as oficinas cadastradas na plataforma.', roles: ['admin'] },
      { text: 'Configurações: sua conta, sua senha e o modo escuro.', roles: ['admin'] },
      { text: 'Dashboard: os números do dia e o que precisa de atenção.', roles: ['owner', 'operator'] },
      {
        text: 'Ordens de Serviço (OS): cada atendimento, do orçamento até a entrega do veículo.',
        roles: ['owner', 'operator'],
      },
      { text: 'Caixa: o dinheiro que entra e sai.', roles: ['owner', 'operator'] },
      {
        text: 'Contas a receber: as parcelas que os clientes ainda devem.',
        roles: ['owner', 'operator'],
        feature: 'receivables',
      },
      {
        text: 'Cadastros (clientes, veículos, produtos, grupos e serviços): o que você usa para montar uma OS.',
        roles: ['owner', 'operator'],
      },
      {
        text: 'Configurações: conta, modo escuro, logo, taxas de cartão, usuários e auditoria.',
        roles: ['owner'],
      },
      { text: 'Configurações: sua conta, sua senha e o modo escuro.', roles: ['operator'] },
      'No celular, os atalhos ficam embaixo e o restante em "Menu". "Sair" encerra o seu acesso neste aparelho.',
    ],
  },
  'shell.impersonation': {
    title: 'Acesso de suporte',
    lines: [
      'Você entrou nesta oficina como administrador, com as permissões do dono. O acesso dura no máximo 2 horas.',
      'O que fizer fica registrado na auditoria da oficina. A senha de ninguém muda.',
      '"Voltar para Empresas" encerra o acesso.',
    ],
  },

  // ---- Dashboard ----
  'dash.customize': {
    title: 'Personalizar o dashboard',
    lines: [
      'Marque o que quer ver e desmarque o que quer esconder. As setas ↑ e ↓ mudam a ordem dos cartões dentro do mesmo grupo.',
      'A escolha vale só neste navegador e neste aparelho.',
      { text: '"no gráfico" indica um cartão que não aparece enquanto o gráfico que o substitui estiver marcado.' },
    ],
  },
  'dash.action': {
    title: 'Precisa de atenção',
    lines: [
      'Abertas há +7 dias: OS abertas, em andamento ou aguardando peça criadas há 7 dias ou mais.',
      'Estoque baixo: peças com estoque igual ou menor que o mínimo (só as que têm mínimo maior que zero).',
      'Entregues hoje: veículos entregues hoje.',
      'Clientes hoje: clientes com OS aberta ou entregue hoje. A lista aberta pelo cartão mostra as OS abertas hoje.',
      'Toque em um cartão para abrir a lista. Borda vermelha pede atenção.',
    ],
  },
  'dash.main': {
    title: 'Números principais',
    lines: [
      'Faturamento mês: o que entrou no caixa desde o dia 1, menos devoluções. Aportes não contam.',
      { text: 'Resultado no mês: faturamento menos despesas. Aportes e retiradas não contam.', roles: ['owner'] },
      {
        text: 'A seta abaixo do faturamento compara com o mesmo período do mês passado.',
        roles: ['owner'],
      },
      'Ticket médio: valor médio das OS entregues no mês.',
      'Saldo caixa: saldo do caixa aberto agora. Com o caixa fechado, mostra zero.',
      'Toque em um cartão para abrir a tela correspondente.',
    ],
  },
  'dash.other': {
    title: 'Outros indicadores',
    lines: [
      'OS abertas, Em andamento, Aguard. peça e Prontas: quantas OS de serviço estão em cada situação.',
      'Orçamentos pendentes: esperando a resposta do cliente.',
      'A receber e Em atraso: parcelas ainda não pagas, e as que já venceram.',
      'Faturamento hoje e da semana (a partir de segunda-feira); Despesas mês: saídas do caixa, sem retiradas nem devoluções.',
      'Canceladas no mês e os totais de clientes, veículos e produtos começam escondidos; use "Personalizar".',
    ],
  },
  'dash.workshop': {
    title: 'OS no pátio',
    lines: ['Quantas OS estão em cada etapa, do orçamento pendente até pronta. Toque em uma barra para ver a lista.'],
  },
  'dash.receivables': {
    title: 'A receber por vencimento',
    lines: [
      'Quanto falta receber das parcelas, separado por prazo. Em vermelho, o que já venceu.',
      'Toque no total ou em "Em atraso" para abrir Contas a receber.',
    ],
  },
  'dash.months': {
    title: 'Faturamento e despesas por mês',
    lines: [
      'Os últimos 6 meses, contando o atual. Passe o mouse ou toque em um mês para ver os valores.',
      'Aportes e retiradas não contam.',
    ],
  },
  'dash.mix': {
    title: 'Peças e serviços do mês',
    lines: [
      'Divide o valor das OS entregues neste mês entre peças e serviços, já pagas ou não.',
      'Por isso pode ser diferente do faturamento, que conta só o que entrou no caixa.',
    ],
  },

  // ---- Lista de OS ----
  'os.list': {
    title: 'Ordens de Serviço',
    lines: [
      'OS é a ficha de um atendimento: cliente, veículo, peças, serviços e valores.',
      '"Nova OS" abre uma ficha nova. Toque no número para abrir uma OS.',
      'A lista mostra número, cliente, veículo, status, tipo, data de abertura e total.',
      '"(vencido)" é um orçamento cuja validade já passou.',
    ],
  },
  'os.filters': {
    title: 'Filtros da lista',
    lines: [
      'Combine status, tipo, nome do cliente e placa; vale um pedaço do nome ou da placa. A lista muda sozinha.',
      '"De" e "Até" olham a data de abertura. Com o status "Entregue" ou "Cancelado", olham a data de fechamento.',
      '"Há 7+ dias" mostra o que está aberto, em andamento ou aguardando peça há 7 dias ou mais.',
      'No celular, toque em "Filtros" para mostrar os campos. O número entre parênteses conta os filtros ligados.',
    ],
  },
  'os.status': {
    title: 'Situações e tipos',
    lines: [
      'Aberto: criada, o serviço ainda não começou.',
      'Em andamento: o serviço está sendo feito.',
      'Aguard. peça: parado esperando uma peça.',
      'Pronto: serviço terminado, veículo esperando o cliente.',
      'Entregue: veículo entregue. Não pode mais ser alterada.',
      'Cancelado: encerrada sem entrega. Não pode mais ser alterada.',
      'Tipo "Orçamento": proposta esperando resposta. Aprovado, vira "Serviço" com o mesmo número.',
    ],
  },

  // ---- Formulário da OS ----
  'os.form.client': {
    title: 'Cliente e veículo',
    lines: [
      'O cliente é obrigatório. O veículo é opcional e a lista mostra só os do cliente escolhido.',
      'Não achou? Cadastre antes em Clientes e em Veículos.',
    ],
  },
  'os.form.type': {
    title: 'Serviço ou orçamento',
    lines: [
      '"Serviço": o trabalho já está autorizado.',
      '"Orçamento": espera a aprovação do cliente. Antes dela não há início do serviço, dinheiro no caixa nem baixa de estoque.',
      'O campo fica travado quando a OS já não pode mudar de tipo.',
    ],
  },
  'os.form.mileage': {
    title: 'Quilometragem',
    lines: ['A marcação do painel nesta visita. Fica gravada nesta OS; o cadastro do veículo não muda.'],
  },
  'os.form.validity': {
    title: 'Validade do orçamento',
    lines: [
      'Último dia em que o cliente pode aprovar. A sugestão é de 10 dias e não pode ser uma data passada.',
      'Vencido, é preciso editar e colocar uma nova validade para aprovar.',
    ],
  },
  'os.form.notes': {
    title: 'Observações',
    lines: [
      'Anotações da OS, como o pedido do cliente. Aparecem na tela da OS e também na impressão, então não escreva o que o cliente não deve ler.',
    ],
  },
  'os.form.items': {
    title: 'Itens da OS',
    lines: [
      'Busque pelo nome, código interno ou código do fabricante e toque no resultado. Com leitor de código de barras, basta ler.',
      'Só aparecem peças e serviços já cadastrados. A busca mostra o preço e, nas peças, o estoque.',
      'Ajuste "Qtd" (aceita vírgula) e "Valor unit." Isso muda só esta OS. "Remover" tira o item.',
      'O estoque só baixa quando o veículo é entregue.',
    ],
  },
  'os.form.save': {
    title: 'Salvar a OS',
    lines: [
      '"Total previsto" é uma prévia; o valor final é calculado ao salvar.',
      '"Salvar OS" grava e abre a ficha. É preciso ter cliente e ao menos um item. "Cancelar" volta sem gravar.',
      {
        text: 'Ao editar um orçamento, o link já enviado ao cliente deixa de valer. Gere outro depois.',
        feature: 'approval_link',
      },
    ],
  },

  // ---- Detalhe da OS ----
  'os.actions': {
    title: 'Botões desta OS',
    lines: [
      'Aparecem só os botões que servem para a situação atual.',
      '"Iniciar serviço" → Em andamento. "Aguardar peça" pausa; "Peça chegou" retoma.',
      '"Finalizar serviço" → Pronto.',
      '"Entregar veículo": se faltar pagar, abre a tela de pagamento; senão, entrega na hora. Baixa o estoque das peças e não tem como desfazer.',
      '"Editar" muda cliente, veículo, itens e observações enquanto a OS não está entregue nem cancelada.',
      {
        text: '"Enviar por WhatsApp" (orçamento) e "Avisar por WhatsApp" (pronto) preparam a mensagem para você conferir.',
        feature: 'whatsapp',
      },
      '"Imprimir" abre a impressão do navegador, onde também dá para salvar em PDF.',
    ],
  },
  'os.cancel': {
    title: 'Cancelar ou excluir a OS',
    lines: [
      '"Cancelar OS" encerra sem entrega, sem mexer no estoque. O que o cliente já pagou fica no caixa até você usar "Devolver".',
      'Em um orçamento sem resposta, use "Recusar orçamento".',
      {
        text: '"Excluir" tira a OS das listas; o que já foi lançado no caixa continua. Não é permitido com parcelas a receber ou, em OS não encerrada, com sinal pago.',
        roles: ['owner'],
      },
    ],
  },
  'os.items': {
    title: 'Itens e total',
    lines: [
      'Peças e serviços desta OS, com quantidade, preço de cada um e total. "Total geral" soma tudo.',
      'Se o cliente aprovou só uma parte do orçamento, o resto aparece em "Itens recusados pelo cliente" e não é cobrado.',
    ],
  },
  'os.info': {
    title: 'Dados da OS',
    lines: [
      'Cliente, veículo, quilometragem e datas de abertura e de fechamento (entrega ou cancelamento).',
      'Em orçamentos, mostra a validade e a resposta: aprovado, em parte ou recusado, quando e como.',
      { text: 'As linhas "WhatsApp" mostram a última mensagem preparada ou enviada.', feature: 'whatsapp' },
    ],
  },
  'os.budget': {
    title: 'Registrar a resposta do cliente',
    lines: [
      'Use quando o cliente responder por telefone, mensagem ou no balcão.',
      'Desmarque o que ele não aprovou. "Aprovar orçamento" transforma a OS em serviço só com os itens marcados.',
      '"Recusar orçamento" encerra a OS como cancelada.',
      '"Como o cliente respondeu" é uma anotação opcional.',
      'Orçamento vencido só pode ser aprovado depois de editar a validade.',
    ],
  },
  'os.link': {
    title: 'Link para o cliente aprovar',
    lines: [
      'O cliente abre no celular, escolhe os itens e responde sem senha. Quem tiver o link pode responder.',
      '"Gerar link" mostra o endereço. Copie agora: ele não aparece de novo ao reabrir a tela.',
      '"Gerar outro link" mantém os anteriores (até 5; depois o mais antigo deixa de valer). "Cancelar link" invalida todos.',
      'Se o orçamento for editado, os links param de valer.',
      'A resposta aparece nesta OS; o sistema não avisa, então confira.',
    ],
  },
  'os.message': {
    title: 'Mensagem de WhatsApp',
    lines: [
      'Confira o número e o texto. O número vem do cadastro do cliente (WhatsApp ou, sem ele, o celular).',
      '"Abrir WhatsApp" abre a conversa com o texto pronto: a mensagem só sai quando você tocar em enviar no WhatsApp.',
      '"Enviar mensagem" (envio automático, quando contratado) envia direto, sem abrir o WhatsApp.',
    ],
  },
  'os.payments': {
    title: 'Pagamentos',
    lines: [
      '"Pago" é o que o cliente já deu; "Saldo" é o que falta.',
      '"Registrar sinal" lança um pagamento antes da entrega. Precisa do caixa aberto.',
      '"Devolver" lança uma saída no caixa e devolve dinheiro de uma OS não entregue.',
      {
        text: 'Depois da entrega a prazo, as parcelas aparecem aqui e são recebidas em Contas a receber.',
        feature: 'receivables',
      },
      { text: 'Se houver parcelas antigas, "Receber parcelas" leva até elas.', without: 'receivables' },
      '"Sem lançamento" é valor não pago nem parcelado: lance em Caixa, "OS finalizadas".',
    ],
  },
  'os.payments.form': {
    title: 'Valor e forma de pagamento',
    lines: [
      'Digite o valor em reais, como 150,00, e escolha como foi pago.',
      'O lançamento é feito no caixa aberto: recebimento entra, devolução sai. Em cartão, a taxa cadastrada sai como despesa nos recebimentos.',
    ],
  },
  'os.delivery': {
    title: 'Entregar o veículo',
    lines: [
      '"Recebido agora": o valor e a forma de pagamento. "Dividir em outra forma" usa mais de uma.',
      {
        text: 'Se receber menos que o saldo, o resto vira parcelas (1 a 48). Informe quantas e o primeiro vencimento.',
        feature: 'receivables',
      },
      { text: 'O saldo todo precisa ser recebido agora.', without: 'receivables' },
      'Para receber algo agora, o caixa precisa estar aberto.',
      '"Confirmar entrega" encerra a OS, lança o dinheiro no caixa e baixa o estoque. Não tem como desfazer.',
    ],
  },
  'os.inspection': {
    title: 'Vistoria de entrada',
    lines: [
      'Registra como o veículo chegou: combustível, avarias, o que falta, pertences e fotos.',
      {
        text: '"Preencher/Editar vistoria" abre a lista. "Adicionar fotos" aceita até 12; em "Foto de" diga do que é a foto. Toque em uma foto para ampliar ou remover.',
        feature: 'inspection',
      },
      'Depois de entregue ou cancelada, a vistoria não muda mais.',
      'A impressão leva o checklist, sem as fotos.',
    ],
  },
  'os.inspection.form': {
    title: 'Preencher a vistoria',
    lines: [
      'Marque "OK", "Avaria" ou "Não tem" só no que você conferiu. O que ficar sem resposta não aparece na OS.',
      'Em "Avaria", escreva o que viu. "Limpar" apaga a resposta do item.',
      'Anote pertences deixados no veículo e observações. "Salvar vistoria" grava.',
    ],
  },

  // ---- Caixa ----
  'cash.tabs': {
    title: 'Caixa atual e Histórico',
    lines: ['"Caixa atual": o caixa aberto agora. Só existe um por vez.', '"Histórico": os caixas já fechados.'],
  },
  'cash.open': {
    title: 'Abrir o caixa',
    lines: [
      '"Saldo inicial" é o dinheiro em espécie que já está na gaveta. Sem troco, deixe 0,00.',
      'Com o caixa aberto é possível lançar movimentos e receber de clientes.',
    ],
  },
  'cash.summary': {
    title: 'Resumo do caixa',
    lines: [
      'Saldo atual = saldo inicial + entradas − saídas, somando todas as formas de pagamento.',
      '"Dinheiro na gaveta" é o que deve haver em espécie. Pix, cartões e boleto aparecem separados.',
    ],
  },
  'cash.actions': {
    title: 'Botões do caixa',
    lines: [
      '"Novo movimento": lança uma entrada ou saída que não vem direto de uma OS.',
      '"OS finalizadas": lança valores de OS entregues que ficaram sem pagamento e sem parcela.',
      '"Fechar caixa": encerra o caixa depois de contar o dinheiro.',
      'O filtro mostra todos os movimentos, só entradas ou só saídas.',
    ],
  },
  'cash.movements': {
    title: 'Movimentos',
    lines: [
      'Cada linha é uma entrada (+) ou saída (−), com data, descrição, categoria e forma de pagamento.',
      {
        text: '"Editar" vale para lançamentos manuais. "Excluir" desfaz o lançamento; se for de uma OS, o valor volta a ficar em aberto. A taxa de cartão sai junto com o recebimento.',
        roles: ['owner'],
      },
      { text: 'Lançou errado? Só o dono pode editar ou excluir um movimento.', roles: ['operator'] },
      'Em caixa fechado, ninguém edita nem exclui movimentos.',
    ],
  },
  'cash.movement.category': {
    title: 'Categoria do movimento',
    lines: [
      'Diz para que foi o dinheiro.',
      '"Aporte" (dinheiro que o dono coloca) e "Retirada" (que ele tira) mexem no caixa, mas não contam como faturamento nem despesa.',
      '"Devolução" em uma saída reduz o faturamento.',
    ],
  },
  'cash.movement': {
    title: 'Lançar um movimento',
    lines: [
      'Escolha "Entrada" (dinheiro que chega) ou "Saída" (que sai), a categoria, uma descrição, o valor e a forma de pagamento.',
      'Para receber de uma OS, use a própria OS: assim o saldo dela é atualizado.',
    ],
  },
  'cash.close': {
    title: 'Fechar o caixa',
    lines: [
      'Conte o dinheiro em espécie da gaveta e digite o total. O valor esperado aparece no campo.',
      'A diferença fica registrada só como informação; não cria movimento nem muda o saldo.',
      'Caixa fechado não reabre: para continuar, abra um novo.',
    ],
  },
  'cash.pending': {
    title: 'OS sem lançamento',
    lines: [
      'OS entregues com valor que não foi pago nem parcelado.',
      'Marque as OS já recebidas, escolha a forma de pagamento (a mesma para todas) e toque em "Lançar".',
    ],
  },
  'cash.history': {
    title: 'Caixas fechados',
    lines: [
      'Mostra abertura, fechamento, saldo inicial e final. "Diferença na gaveta" é o contado menos o esperado; em vermelho quando não bate.',
      '"Ver movimentos" abre os lançamentos daquele caixa, só para consulta.',
      {
        text: '"Excluir" apaga o caixa e todos os movimentos dele. Pede que você digite EXCLUIR e não tem volta.',
        roles: ['owner'],
      },
    ],
  },
  'cash.delete': {
    title: 'Excluir um caixa',
    lines: [
      'Apaga o caixa e todos os seus movimentos; os valores ficam apenas na auditoria.',
      'Digite EXCLUIR, em maiúsculas, para liberar o botão "Confirmar". "Voltar" desiste.',
    ],
  },

  // ---- Contas a receber ----
  'receivables.filters': {
    title: 'Filtros e total',
    lines: [
      '"Pendentes" são as abertas e as vencidas. Filtre também por situação e nome do cliente.',
      '"Total a receber" soma o que falta das parcelas do filtro escolhido.',
    ],
  },
  'receivables.list': {
    title: 'Parcelas',
    lines: [
      'Situações: "Aberta" (ainda no prazo), "Vencida" (passou do vencimento) e "Paga".',
      '"Parcela 2/3" é a segunda de três. "Saldo" é o que falta dela.',
      '"Receber" lança o pagamento no caixa (precisa estar aberto) e aceita valor parcial.',
      '"Reagendar" muda o vencimento; a data não pode ser passada.',
      'Toque no número da OS para abri-la.',
    ],
  },

  // ---- Cadastros ----
  'clients.page': {
    title: 'Clientes',
    lines: [
      'Cadastro de quem leva o veículo à oficina. É obrigatório para abrir uma OS.',
      '"Adicionar cliente" cria um novo. A busca procura por nome, telefone, WhatsApp ou CPF/CNPJ.',
      '"Com OS" mostra só quem já tem ordem de serviço.',
    ],
  },
  'clients.list': {
    title: 'Lista de clientes',
    lines: [
      'Mostra nome, telefone (ou WhatsApp) e CPF/CNPJ.',
      '"Editar" muda os dados. "Excluir" apaga o cliente e os veículos dele; quem tem OS não pode ser excluído.',
    ],
  },
  'clients.whatsapp': {
    title: 'WhatsApp do cliente',
    lines: [
      'Informe com DDD.',
      {
        text: 'É o número usado nas mensagens; sem ele, o sistema tenta o telefone, se for celular.',
        feature: 'whatsapp',
      },
    ],
  },
  'vehicles.page': {
    title: 'Veículos',
    lines: [
      'Cada veículo pertence a um cliente.',
      '"Adicionar veículo" cria um novo. A busca procura por placa, marca ou modelo.',
      '"Na oficina" mostra veículos com OS aberta, em andamento ou aguardando peça.',
    ],
  },
  'vehicles.list': {
    title: 'Lista de veículos',
    lines: [
      'Mostra placa, veículo, cliente e ano.',
      '"Editar" muda os dados; veículo com OS não muda de cliente. "Excluir" só vale para veículo sem OS.',
    ],
  },
  'vehicles.plate': {
    title: 'Placa ou modelo',
    lines: ['Preencha ao menos um dos dois. A placa tem até 7 letras e números; traço e espaço são ignorados.'],
  },
  'products.page': {
    title: 'Produtos e estoque',
    lines: [
      'Peças que a oficina vende, com preço e quantidade em estoque.',
      '"Adicionar peça" cria uma nova; antes, crie um grupo em Grupos de produtos.',
      'A busca procura por descrição ou código. Filtre por grupo (o principal inclui os subgrupos) ou por "Estoque baixo".',
    ],
  },
  'products.list': {
    title: 'Lista de peças',
    lines: [
      'Estoque em destaque: chegou ao mínimo ou ficou abaixo dele.',
      '"Editar" muda o cadastro, mas não o estoque. "Movimentar" registra entrada ou saída de estoque.',
      '"Excluir" tira a peça do cadastro; as OS que já a usam continuam com o item.',
      'A entrega de uma OS baixa o estoque sozinha.',
    ],
  },
  'products.group': {
    title: 'Grupo e código interno',
    lines: [
      'O grupo define o código interno da peça, como FIL-OLE-0001. Trocar o grupo gera outro código.',
      'O "Código do fabricante" é outro: pode ser a referência da peça ou o código de barras.',
    ],
  },
  'products.stock': {
    title: 'Estoque inicial e mínimo',
    lines: [
      '"Estoque inicial" só aparece ao cadastrar. Depois, use "Movimentar".',
      '"Estoque mínimo": quando o estoque chegar nele, a peça aparece como "Estoque baixo". Zero não avisa.',
    ],
  },
  'products.cost': {
    title: 'Preço de venda e de custo',
    lines: [
      'O preço de venda é obrigatório, entra na OS e pode ser ajustado lá. O custo é o quanto a oficina paga; não aparece para o cliente.',
    ],
  },
  'products.move': {
    title: 'Movimentar estoque',
    lines: [
      '"Entrada" soma (uma compra, por exemplo); "Saída" tira (perda ou uso fora de OS). Informe a quantidade e, se quiser, o motivo.',
      'Não lance aqui o que vai em uma OS: a entrega já baixa. Essa movimentação não mexe no caixa.',
    ],
  },
  'groups.page': {
    title: 'Grupos de produtos',
    lines: [
      'Organizam as peças e formam o código interno. Há grupos principais e subgrupos (um nível).',
      '"Adicionar grupo" cria um novo. A busca procura por nome ou código.',
    ],
  },
  'groups.list': {
    title: 'Lista de grupos',
    lines: [
      'Mostra o código do grupo e como ficam os códigos das peças.',
      'Com peças ou subgrupos, só o nome pode mudar e o grupo não pode ser excluído.',
    ],
  },
  'groups.prefix': {
    title: 'Sigla e grupo principal',
    lines: [
      'A sigla tem de 2 a 5 letras ou números, sem acento, como FIL.',
      'Em "Dentro do grupo", escolha um principal para criar um subgrupo; o código junta as siglas, como FIL-OLE.',
    ],
  },
  'services.page': {
    title: 'Serviços',
    lines: [
      'Mão de obra que a oficina cobra, com o preço padrão.',
      '"Adicionar serviço" cria um novo. A busca procura pela descrição.',
    ],
  },
  'services.list': {
    title: 'Lista de serviços',
    lines: [
      '"Editar" muda o cadastro; o preço novo vale para os próximos lançamentos, não muda OS já gravadas.',
      '"Excluir" tira o serviço do cadastro; as OS que já o usam continuam com o item.',
    ],
  },
  'record.delete': {
    title: 'Confirmar exclusão',
    lines: ['A exclusão não pode ser desfeita. "Confirmar" apaga; "Voltar" desiste.'],
  },

  // ---- Configurações ----
  'settings.account': {
    title: 'Sua conta',
    lines: [
      { text: 'Mostra seu nome, e-mail e a oficina.', roles: ['owner', 'operator'] },
      { text: 'Mostra seu nome e e-mail.', roles: ['admin'] },
      '"Modo escuro" muda as cores só neste navegador.',
      {
        text: '"Alterar minha senha" pede a senha atual e a nova (12 caracteres ou mais) e encerra seus acessos em outros aparelhos.',
        impersonating: false,
      },
    ],
  },
  'settings.logo': {
    title: 'Logo da empresa',
    lines: [
      'Aparece no topo da impressão da OS. Use PNG, JPG ou WebP.',
      '"Enviar logo" ou "Trocar logo" escolhe o arquivo; "Remover" volta a imprimir sem logo.',
    ],
  },
  'settings.fees': {
    title: 'Taxas de cartão',
    lines: [
      'Percentual que a maquininha desconta no crédito e no débito, de 0 a 50.',
      'A cada recebimento de OS no cartão, a taxa entra no caixa como saída. Vale para os próximos recebimentos.',
    ],
  },
  'settings.users': {
    title: 'Usuários',
    lines: [
      '"Adicionar usuário" cria o acesso de alguém da equipe. "Editar" muda nome, perfil, senha ou desativa.',
      'Na lista, "owner" é o dono (faz tudo) e "operator" é o operador.',
      'O operador não exclui OS, não edita nem exclui movimentos ou caixas, e não vê usuários, auditoria, logo, taxas nem os gráficos financeiros.',
    ],
  },
  'settings.user.form': {
    title: 'Dados do usuário',
    lines: [
      'A senha precisa ter 12 caracteres ou mais. Na edição, deixe em branco para manter a atual.',
      'Trocar a senha ou desmarcar "Ativo" desconecta a pessoa. Ninguém muda o próprio perfil nem se desativa.',
    ],
  },
  'settings.audit': {
    title: 'Auditoria',
    lines: [
      'Histórico de quem fez o quê, do mais novo para o mais antigo (até 500 registros). Toque no título para abrir.',
      '"O quê" e "Ação" aparecem em inglês. Por exemplo: work_order (OS), cash_register (caixa), create (criou), update (alterou), delete (excluiu).',
      '"Administrador da plataforma" indica o acesso de suporte.',
    ],
  },
  'settings.password': {
    title: 'Alterar minha senha',
    lines: [
      'Digite a senha atual e repita a nova, com 12 caracteres ou mais, diferente da atual.',
      'Este aparelho continua conectado; os outros são desconectados.',
    ],
  },

  // ---- Empresas (administrador da plataforma) ----
  'companies.page': {
    title: 'Empresas',
    lines: [
      'Cada empresa é uma oficina com dados separados.',
      '"Adicionar empresa" cadastra a oficina e o acesso do dono.',
      '"Funcionalidades" liga ou desliga recursos para todas as empresas.',
      'Busque por nome, CNPJ ou e-mail, e filtre por ativas ou inativas.',
    ],
  },
  'companies.list': {
    title: 'Lista de empresas',
    lines: [
      'Mostra responsável, número de usuários, último acesso e situação: "Ativa" ou "Inativa" (ninguém dela entra).',
      '"Acessar" entra na oficina para dar suporte (só empresas ativas).',
      '"Editar" muda o cadastro e ativa ou desativa.',
      '"Funcionalidades" define exceções para aquela empresa.',
      '"Redefinir senha" cria uma nova senha para o dono.',
    ],
  },
  'companies.new': {
    title: 'Nova empresa',
    lines: [
      'Preencha os dados da oficina e o responsável. O "E-mail de acesso" e a "Senha inicial" (12 caracteres ou mais) são o primeiro login dele.',
      'O e-mail não pode estar em uso.',
    ],
  },
  'companies.edit': {
    title: 'Editar empresa',
    lines: [
      'Nome, documento, telefone e endereço aparecem na impressão das OS.',
      'Desmarcar "Ativa" desconecta e bloqueia todos os usuários da oficina, sem apagar dados.',
    ],
  },
  'companies.reset': {
    title: 'Redefinir senha do dono',
    lines: [
      'Informe o e-mail de um dono desta empresa e a nova senha (12 caracteres ou mais).',
      'Ele é reativado, se estiver inativo, e desconectado dos aparelhos. Avise a senha por um meio seguro.',
    ],
  },
  'companies.access': {
    title: 'Acessar a empresa',
    lines: [
      'Você passa a ver a oficina como o dono, por até 2 horas, e tudo fica na auditoria dela.',
      '"Voltar para Empresas", no topo, encerra o acesso.',
    ],
  },
  'companies.features': {
    title: 'Funcionalidades',
    lines: [
      'Em "Funcionalidades" do topo, a chave geral vale para todas as empresas sem escolha própria.',
      'Na linha de uma empresa, a escolha dela vale mais; "Seguir a geral" remove a exceção.',
      'Desligar não apaga dados. "Salvar" aplica.',
    ],
  },
} satisfies Record<string, Topic>
