import { Link, Outlet, createRootRoute } from '@tanstack/react-router'
import { TanStackRouterDevtools } from '@tanstack/react-router-devtools'

export const Route = createRootRoute({
  component: RootComponent,
})

function RootComponent() {
  return (
    <>
      <div className="p-2 flex gap-2 text-lg">
        <Link
          to="/"
          activeProps={{
            className: 'font-bold text-primary',
          }}
          activeOptions={{ exact: true }}
        >
          Novo Agendamento
        </Link>{' '}
        <Link
          to="/agendamentos"
          activeProps={{
            className: 'font-bold text-primary',
          }}
        >
          Ver Agendamentos
        </Link>
        <Link
          to="/version"
          activeProps={{
            className: 'font-bold text-primary',
          }}
        >
          Versão
        </Link>
      </div>
      <hr />
      <Outlet />
      <TanStackRouterDevtools position="bottom-right" />
    </>
  )
}