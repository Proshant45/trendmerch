export type AdminLoginInput = {
  email: string
  password: string
}

export type AdminLoginResult =
  | {
      ok: true
    }
  | {
      ok: false
      message: string
    }

export async function requestAdminLogin(
  input: AdminLoginInput
): Promise<AdminLoginResult> {
  void input

  await new Promise((resolve) => setTimeout(resolve, 400))

  return {
    ok: false,
    message: "Admin authentication is waiting on the backend endpoint.",
  }
}
