-- Dados de exemplo para teste do sistema

-- Inserir funcionários de exemplo
INSERT INTO funcionarios (nome, email, cargo, departamento, data_contratacao, ativo) VALUES
('João Silva', 'joao.silva@empresa.com', 'Vendedor', 'Vendas', '2023-01-15', true),
('Maria Santos', 'maria.santos@empresa.com', 'Gerente de Vendas', 'Vendas', '2022-06-10', true),
('Pedro Oliveira', 'pedro.oliveira@empresa.com', 'Vendedor', 'Vendas', '2023-03-20', true),
('Ana Costa', 'ana.costa@empresa.com', 'Analista de Marketing', 'Marketing', '2023-02-01', true),
('Carlos Pereira', 'carlos.pereira@empresa.com', 'Coordenador de Leads', 'Marketing', '2022-09-15', true);

-- Inserir vendas de exemplo para diferentes períodos
INSERT INTO vendas (funcionario_id, produto, valor, quantidade, data, status) VALUES
-- Vendas do mês atual (agosto 2025)
(1, 'Software CRM Premium', 5000.00, 1, '2025-08-01', 'concluida'),
(1, 'Consultoria em Vendas', 1500.00, 1, '2025-08-05', 'concluida'),
(2, 'Software CRM Empresarial', 15000.00, 1, '2025-08-03', 'concluida'),
(3, 'Software CRM Básico', 2000.00, 1, '2025-08-07', 'concluida'),
(3, 'Treinamento em Vendas', 800.00, 1, '2025-08-10', 'concluida'),

-- Vendas do mês passado (julho 2025)
(1, 'Software CRM Premium', 5000.00, 2, '2025-07-15', 'concluida'),
(2, 'Software CRM Empresarial', 12000.00, 1, '2025-07-20', 'concluida'),
(3, 'Software CRM Básico', 2000.00, 3, '2025-07-25', 'concluida'),
(1, 'Consultoria em Vendas', 1500.00, 2, '2025-07-28', 'concluida'),

-- Vendas trimestre anterior
(1, 'Software CRM Premium', 5000.00, 1, '2025-06-10', 'concluida'),
(2, 'Software CRM Empresarial', 18000.00, 1, '2025-06-15', 'concluida'),
(3, 'Software CRM Básico', 2000.00, 2, '2025-05-20', 'concluida'),
(1, 'Treinamento em Vendas', 800.00, 3, '2025-05-25', 'concluida'),
(2, 'Consultoria em Vendas', 1500.00, 1, '2025-04-30', 'concluida');

-- Inserir leads de exemplo
INSERT INTO leads (nome, email, telefone, empresa, fonte, status, responsavel_id, valor_estimado, data_contato, observacoes) VALUES
-- Leads novos
('Roberto Lima', 'roberto@techcorp.com', '(11) 99999-1111', 'TechCorp Ltda', 'Site', 'novo', 5, 8000.00, '2025-08-12', 'Interessado em CRM Premium'),
('Fernanda Alves', 'fernanda@inovacao.com', '(21) 88888-2222', 'Inovação S.A.', 'WhatsApp', 'novo', 5, 15000.00, '2025-08-11', 'Empresa em crescimento'),
('Lucas Rodrigues', 'lucas@startup.io', '(31) 77777-3333', 'Startup Solutions', 'Indicação', 'contato', 1, 5000.00, '2025-08-10', 'Primeiro contato realizado'),

-- Leads em andamento
('Mariana Costa', 'mariana@consultoria.com', '(41) 66666-4444', 'Consultoria Pro', 'Site', 'qualificado', 2, 12000.00, '2025-08-05', 'Reunião agendada para próxima semana'),
('Eduardo Santos', 'eduardo@comercio.com', '(51) 55555-5555', 'Comércio Digital', 'WhatsApp', 'proposta', 1, 7500.00, '2025-08-01', 'Proposta enviada, aguardando retorno'),

-- Leads fechados
('Patricia Souza', 'patricia@vendas.com', '(61) 44444-6666', 'Vendas & Cia', 'Indicação', 'fechado', 2, 10000.00, '2025-07-20', 'Fechado em 15 dias'),
('Gabriel Ferreira', 'gabriel@marketing.com', '(71) 33333-7777', 'Marketing Total', 'Site', 'fechado', 3, 4000.00, '2025-07-15', 'Cliente satisfeito'),

-- Leads perdidos
('Amanda Silva', 'amanda@concorrente.com', '(81) 22222-8888', 'Concorrente Corp', 'WhatsApp', 'perdido', 1, 6000.00, '2025-07-10', 'Optou pela concorrência'),
('Rafael Mendes', 'rafael@orcamento.com', '(91) 11111-9999', 'Orçamentos Ltd', 'Site', 'perdido', 3, 3000.00, '2025-07-05', 'Orçamento muito alto');

-- Leads da semana atual para relatórios
INSERT INTO leads (nome, email, telefone, empresa, fonte, status, responsavel_id, valor_estimado, data_contato, observacoes) VALUES
('Daniel Costa', 'daniel@novatech.com', '(11) 12345-6789', 'Nova Tech', 'WhatsApp', 'novo', 5, 9000.00, '2025-08-12', 'Lead da semana atual'),
('Camila Santos', 'camila@inovadora.com', '(21) 98765-4321', 'Inovadora Ltda', 'Site', 'contato', 1, 11000.00, '2025-08-11', 'Lead da semana atual'),
('Bruno Oliveira', 'bruno@crescimento.com', '(31) 55667-7889', 'Crescimento Corp', 'Indicação', 'novo', 2, 13000.00, '2025-08-10', 'Lead da semana atual');