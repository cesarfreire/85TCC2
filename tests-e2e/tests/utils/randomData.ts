export const randomEmail = () =>
  `test_${Math.random().toString(36).substring(7)}@example.com`

export const randomName = () =>
  `Test User ${Math.random().toString(36).substring(7)}`

export const randomPassword = () => `${Math.random().toString(36).substring(2)}`

export const randomTime = () => {
  const hours = Math.floor(Math.random() * 24)
    .toString()
    .padStart(2, "0")
  const minutes = Math.floor(Math.random() * 60)
    .toString()
    .padStart(2, "0")
  return `${hours}:${minutes}`
}

export const randomDate = () => {
  const year = new Date().getFullYear() + Math.floor(Math.random() * 5) + 1
  const month = (Math.floor(Math.random() * 12) + 1).toString().padStart(2, "0")
  const day = (Math.floor(Math.random() * 28) + 1).toString().padStart(2, "0")
  return `${year}-${month}-${day}`
}