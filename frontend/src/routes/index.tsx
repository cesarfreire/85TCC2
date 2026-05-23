import { createFileRoute } from '@tanstack/react-router'
import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import type { Agendamento } from '@/lib/types'

export const Route = createFileRoute('/')({
  component: HomeComponent,
})

const createAgendamento = async (newAgendamento: Agendamento) => {
  const response = await fetch('http://localhost:8080/agendamentos', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(newAgendamento),
  })

  if (!response.ok) {
    throw new Error('Erro ao realizar agendamento.')
  }

  return response.json()
}

function HomeComponent() {
  const queryClient = useQueryClient()
  const [formData, setFormData] = useState<Agendamento>({
    nome: '',
    data: '',
    hora: '',
    descricao: '',
  })
  const [message, setMessage] = useState('')

  const mutation = useMutation({
    mutationFn: createAgendamento,
    onSuccess: () => {
      setMessage('Agendamento realizado com sucesso!')
      setFormData({
        nome: '',
        data: '',
        hora: '',
        descricao: '',
      })
      queryClient.invalidateQueries({ queryKey: ['agendamentos'] })
    },
    onError: (error) => {
      console.error('Erro:', error)
      setMessage(error instanceof Error ? error.message : 'Erro de conexão com o servidor.')
    },
  })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    setMessage('')
    mutation.mutate(formData)
  }

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
    const { name, value } = e.target
    setFormData((prev) => ({ ...prev, [name]: value }))
  }

  return (
    <div className="max-w-md mx-auto p-6 bg-white rounded-xl shadow-md space-y-4 mt-10">
      <h2 className="text-2xl font-bold text-center">Novo Agendamento</h2>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label htmlFor="nome" className="block text-sm font-medium text-gray-700">Nome</label>
          <input
            type="text"
            id="nome"
            name="nome"
            value={formData.nome}
            onChange={handleChange}
            required
            className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm p-2 focus:ring-primary focus:border-primary"
          />
        </div>
        <div>
          <label htmlFor="data" className="block text-sm font-medium text-gray-700">Data</label>
          <input
            type="date"
            id="data"
            name="data"
            value={formData.data}
            onChange={handleChange}
            required
            className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm p-2 focus:ring-primary focus:border-primary"
          />
        </div>
        <div>
          <label htmlFor="hora" className="block text-sm font-medium text-gray-700">Hora</label>
          <input
            type="time"
            id="hora"
            name="hora"
            value={formData.hora}
            onChange={handleChange}
            required
            className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm p-2 focus:ring-primary focus:border-primary"
          />
        </div>
        <div>
          <label htmlFor="descricao" className="block text-sm font-medium text-gray-700">Descrição</label>
          <textarea
            id="descricao"
            name="descricao"
            value={formData.descricao}
            onChange={handleChange}
            rows={3}
            className="mt-1 block w-full border border-gray-300 rounded-md shadow-sm p-2 focus:ring-primary focus:border-primary"
          />
        </div>
        <Button type="submit" className="w-full" disabled={mutation.isPending}>
          {mutation.isPending ? 'Agendando...' : 'Agendar'}
        </Button>
      </form>
      {message && (
        <p id="message" className={`text-center font-medium ${message.includes('sucesso') ? 'text-green-600' : 'text-red-600'}`}>
          {message}
        </p>
      )}
    </div>
  )
}