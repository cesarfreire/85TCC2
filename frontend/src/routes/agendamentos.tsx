import { createFileRoute } from '@tanstack/react-router'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import type { Agendamento } from '@/lib/types'
import api from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Trash } from '@phosphor-icons/react'

export const Route = createFileRoute('/agendamentos')({
  component: AgendamentosComponent,
})

const fetchAgendamentos = async (): Promise<Agendamento[]> => {
  const response = await api.get<Agendamento[]>('/agendamentos')
  return response.data
}

const deleteAgendamento = async (id: number) => {
  await api.delete(`/agendamentos?id=${id}`)
}

function AgendamentosComponent() {
  const queryClient = useQueryClient()
  const {
    data,
    isLoading,
    isError,
    error,
  } = useQuery({
    queryKey: ['agendamentos'],
    queryFn: fetchAgendamentos,
  })

  const mutation = useMutation({
    mutationFn: deleteAgendamento,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['agendamentos'] })
    },
    onError: (error) => {
      console.error('Erro ao deletar:', error)
      alert('Erro ao deletar agendamento.')
    },
  })

  const agendamentos = data ?? []

  if (isLoading) return <div className="p-4 text-center text-xl">Carregando...</div>
  if (isError) return <div className="p-4 text-center text-red-600 text-xl">{error instanceof Error ? error.message : 'Erro de conexão com o servidor.'}</div>

  return (
    <div className="max-w-4xl mx-auto p-6">
      <h2 className="text-2xl font-bold mb-6">Lista de Agendamentos</h2>
      <div className="grid gap-4 md:grid-cols-2">
        {agendamentos.length === 0 ? (
          <p className="text-center col-span-2 text-gray-500">Nenhum agendamento encontrado.</p>
        ) : (
          agendamentos.map((a) => (
            <div key={a.id} className="agendamento-card p-4 bg-white rounded-lg shadow border border-gray-200">
              <h3 className="text-lg font-semibold text-primary">{a.nome}</h3>
              <div className="flex justify-between text-sm text-gray-600 mt-2">
                <span>Data: {a.data}</span>
                <span>Hora: {a.hora}</span>
              </div>
              <p className="mt-3 text-gray-700">{a.descricao}</p>
              <div className="mt-4 flex justify-end">
                <Button 
                  variant="destructive" 
                  size="sm"
                  onClick={() => {
                    if (confirm('Tem certeza que deseja remover este agendamento?')) {
                      mutation.mutate(a.id!)
                    }
                  }}
                  disabled={mutation.isPending}
                >
                  <Trash className="mr-2" size={16} />
                  Remover
                </Button>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  )
}
