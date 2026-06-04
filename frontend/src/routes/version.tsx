import { createFileRoute } from '@tanstack/react-router'
import { useQuery } from '@tanstack/react-query'
import api from '@/lib/api'

export const Route = createFileRoute('/version')({
  component: VersionComponent,
})

const fetchVersion = async (): Promise<string> => {
  const response = await api.get<string>('/version')
  return response.data
}

function VersionComponent() {
  const {
    data,
    isLoading,
    isError,
    error,
  } = useQuery({
    queryKey: ['version'],
    queryFn: fetchVersion,
  })

  if (isLoading) return <div className="p-4 text-center text-xl">Carregando versão...</div>
  if (isError) return <div className="p-4 text-center text-red-600 text-xl">{error instanceof Error ? error.message : 'Erro ao buscar versão.'}</div>

  return (
    <div className="max-w-2xl mx-auto p-6 mt-10 text-center">
      <div className="bg-white p-8 rounded-xl shadow-lg border border-gray-100">
        <h2 className="text-3xl font-bold mb-4 text-primary">Informações do Sistema</h2>
        <div className="mt-6 p-4 bg-gray-50 rounded-lg inline-block border border-gray-200">
           <span className="text-gray-600 font-medium">Versão Atual:</span>
           <span className="ml-2 text-2xl font-mono font-bold">{data}</span>
        </div>
        <p className="mt-6 text-gray-500 text-sm">
          Este backend está rodando a versão especificada acima.
        </p>
      </div>
    </div>
  )
}
