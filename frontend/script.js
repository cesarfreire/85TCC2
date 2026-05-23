const API_URL = 'http://localhost:8080/agendamentos';

document.addEventListener('DOMContentLoaded', () => {
    const form = document.getElementById('agendamentoForm');
    if (form) {
        form.addEventListener('submit', async (e) => {
            e.preventDefault();
            const messageDiv = document.getElementById('message');
            messageDiv.textContent = 'Enviando...';
            
            const formData = {
                nome: document.getElementById('nome').value,
                data: document.getElementById('data').value,
                hora: document.getElementById('hora').value,
                descricao: document.getElementById('descricao').value
            };

            try {
                const response = await fetch(API_URL, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify(formData)
                });

                if (response.ok) {
                    messageDiv.textContent = 'Agendamento realizado com sucesso!';
                    messageDiv.style.color = 'green';
                    form.reset();
                } else {
                    const error = await response.text();
                    messageDiv.textContent = 'Erro: ' + error;
                    messageDiv.style.color = 'red';
                }
            } catch (err) {
                messageDiv.textContent = 'Erro de conexão: ' + err.message;
                messageDiv.style.color = 'red';
            }
        });
    }
});

async function loadAgendamentos() {
    const listDiv = document.getElementById('agendamentosList');
    if (!listDiv) return;

    try {
        const response = await fetch(API_URL);
        if (response.ok) {
            const agendamentos = await response.json();
            if (agendamentos.length === 0) {
                listDiv.innerHTML = '<p>Nenhum agendamento encontrado.</p>';
                return;
            }

            listDiv.innerHTML = '';
            agendamentos.forEach(a => {
                const card = document.createElement('div');
                card.className = 'agendamento-card';
                card.innerHTML = `
                    <h3>${a.nome}</h3>
                    <p><strong>Data:</strong> ${a.data} | <strong>Hora:</strong> ${a.hora}</p>
                    <p><strong>Descrição:</strong> ${a.descricao || 'Sem descrição'}</p>
                `;
                listDiv.appendChild(card);
            });
        } else {
            listDiv.innerHTML = '<p>Erro ao carregar agendamentos.</p>';
        }
    } catch (err) {
        listDiv.innerHTML = '<p>Erro de conexão ao carregar agendamentos.</p>';
    }
}

window.loadAgendamentos = loadAgendamentos;
