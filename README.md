Fase 1: A Fundação (Infraestrutura Local e Banco de Dados)
Antes de escrever qualquer lógica, precisamos do ambiente rodando no seu computador.

Setup do Workspace (Monorepo): Criar a pasta principal do projeto e dentro dela separar duas pastas: /backend e /frontend.

O docker-compose.yml: Criar esse arquivo na raiz do projeto para subir simultaneamente o PostgreSQL (nosso banco) e o container da Evolution API na sua máquina.

Setup do ORM (Sugestão: Prisma): No /backend, inicializar o Prisma (ou o ORM da sua preferência) e escrever o Schema do banco de dados (aquelas tabelas que definimos: tenants, professionals, services, customers, appointments).

Primeira Migração: Rodar o comando para criar essas tabelas de fato no PostgreSQL local. (A partir daqui, o Cursor já sabe todo o formato dos seus dados e vai autocompletar 90% do seu código backend).

Fase 2: O Motor (Backend Core)
Agora vamos dar vida ao servidor.
5. CRUDs Básicos (Painel do Gerente): Criar as rotas da API para cadastrar Lojista (Tenant), Profissionais e Serviços.
6. Conexão com a Evolution API: Criar o endpoint no seu backend que pede para a Evolution API gerar uma "Instância" nova e devolver o QR Code em base64.
7. O Algoritmo de Agendamento (O Coração do App): Criar a rota que recebe uma data, olha os agendamentos já feitos no banco, olha o horário de almoço do profissional, e devolve um array limpo só com os horários disponíveis (ex: ["09:00", "09:40", "10:20"]).

Fase 3: A Fachada (Frontend - Painel do Lojista)
Com a API pronta, vamos criar onde o gerente vai clicar.
8. Setup do Next.js: Inicializar o projeto na pasta /frontend com TailwindCSS.
9. Tela de Autenticação/Cadastro: Login simples para o lojista entrar no painel.
10. A Tela Zero (QR Code): A página onde ele clica em "Conectar WhatsApp" e o frontend exibe o QR Code que veio do backend.
11. Telas de Configuração: Formulários para ele adicionar os barbeiros/manicures e os serviços/preços.

Fase 4: O Produto Final (Frontend - Link do Cliente)
A tela que vai trazer dinheiro pro lojista.
12. Rota Dinâmica (Ex: /[tenant_name]): A tela focada em mobile.
13. O Fluxo de Compra: Tela 1 (Escolhe o Serviço) -> Tela 2 (Escolhe o Profissional) -> Tela 3 (Calendário com as horas livres) -> Tela 4 (Confirmação).
14. Disparo do WhatsApp: Assim que o cliente confirmar o agendamento no frontend, o backend salva no banco e dispara um comando para a Evolution API mandar a mensagem de confirmação pro cliente.

Fase 5: A Máquina de Retenção (CRON Jobs)
A cereja do bolo que vende o seu software.
15. Rotinas Agendadas: Criar um script no backend (usando node-cron ou similar) que roda todo dia meia-noite, varre a tabela appointments, e dispara as mensagens: "Lembrete: Seu corte é hoje às 14h!" e "Faz 45 dias do seu último corte, vamos agendar?".