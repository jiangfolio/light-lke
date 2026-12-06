/** 与后端 appcfg / passwd 对齐的公开鉴权策略与校验。 */

import isEmail from 'validator/lib/isEmail'

export const USERNAME_MIN_LEN = 3
export const USERNAME_MAX_LEN = 32

/** 仅字母、数字、下划线 */
export const USERNAME_PATTERN = /^[a-zA-Z0-9_]+$/

/** 汉字（禁止出现在密码中） */
const HAN_SCRIPT_RE = /\p{Script=Han}/u

export type AuthPublicPolicy = {
  minLen: number
  complexity: boolean
  captchaLength: number
  otpLength: number
}

export const DEFAULT_AUTH_PUBLIC_POLICY: AuthPublicPolicy = {
  minLen: 8,
  complexity: true,
  captchaLength: 4,
  otpLength: 6,
}

export type AuthConfigItem = {
  config_key?: string
  config_value?: string | number | boolean | null
}

function parseBool(raw: string | undefined, fallback: boolean): boolean {
  if (raw == null || raw === '') return fallback
  return raw === 'true' || raw === '1'
}

function parsePositiveInt(raw: string | undefined, fallback: number): number {
  const n = Number(raw)
  return Number.isFinite(n) && n > 0 ? Math.floor(n) : fallback
}

/** 从 /config/public（或同名字段的安全配置列表）解析策略，缺省回退后端默认值。 */
export function parseAuthPublicPolicy(
  items: AuthConfigItem[] | null | undefined,
): AuthPublicPolicy {
  const map: Record<string, string> = {}
  for (const it of items || []) {
    if (it?.config_key) map[it.config_key] = String(it.config_value ?? '')
  }
  return {
    minLen: parsePositiveInt(map['auth.password_min_len'], DEFAULT_AUTH_PUBLIC_POLICY.minLen),
    complexity: parseBool(
      map['auth.password_complexity_enabled'],
      DEFAULT_AUTH_PUBLIC_POLICY.complexity,
    ),
    captchaLength: parsePositiveInt(
      map['captcha.length'],
      DEFAULT_AUTH_PUBLIC_POLICY.captchaLength,
    ),
    otpLength: parsePositiveInt(map['otp.email_length'], DEFAULT_AUTH_PUBLIC_POLICY.otpLength),
  }
}

/** 密码是否包含汉字。 */
export function passwordContainsChinese(password: string): boolean {
  return HAN_SCRIPT_RE.test(password)
}

/** 是否满足大小写 + 数字 + 特殊字符（与后端 specialRe 一致）。 */
export function isPasswordComplex(password: string): boolean {
  let upper = false
  let lower = false
  let digit = false
  let special = false
  for (const ch of password) {
    if (ch >= 'A' && ch <= 'Z') upper = true
    else if (ch >= 'a' && ch <= 'z') lower = true
    else if (ch >= '0' && ch <= '9') digit = true
    else if (/[^a-zA-Z0-9]/.test(ch)) special = true
  }
  return upper && lower && digit && special
}

/**
 * 校验新密码；通过返回 null，否则返回可展示错误文案。
 * 对齐 common/passwd.ValidateComplexity（含禁止中文）。
 */
export function validateNewPassword(
  password: string,
  policy: Pick<AuthPublicPolicy, 'minLen' | 'complexity'>,
): string | null {
  const minLen = policy.minLen > 0 ? policy.minLen : DEFAULT_AUTH_PUBLIC_POLICY.minLen
  if (!password) return '请输入密码'
  if (passwordContainsChinese(password)) return '密码不能包含中文'
  if (password.length < minLen) return `密码长度至少 ${minLen} 位`
  if (policy.complexity && !isPasswordComplex(password)) {
    return '密码须包含大小写字母、数字和特殊字符'
  }
  return null
}

/** 登录用密码：必填 + 禁止中文（不做长度/复杂度，避免拦历史短密）。 */
export function validateLoginPassword(password: string): string | null {
  if (!password) return '请输入密码'
  if (passwordContainsChinese(password)) return '密码不能包含中文'
  return null
}

/**
 * 用户名：非空、3～32、仅字母数字下划线。
 * 通过返回 null。
 */
export function validateUsername(username: string): string | null {
  const name = username.trim()
  if (!name) return '请输入用户名'
  if (name.length < USERNAME_MIN_LEN || name.length > USERNAME_MAX_LEN) {
    return `用户名长度为 ${USERNAME_MIN_LEN}～${USERNAME_MAX_LEN} 个字符`
  }
  if (!USERNAME_PATTERN.test(name)) {
    return '用户名仅支持字母、数字和下划线'
  }
  return null
}

/** @deprecated 使用 validateUsername */
export function validateUsernameLength(username: string): string | null {
  return validateUsername(username)
}

/** 验证码位数校验；通过返回 null。 */
export function validateCaptchaCode(code: string, captchaLength: number): string | null {
  const len = captchaLength > 0 ? captchaLength : DEFAULT_AUTH_PUBLIC_POLICY.captchaLength
  if (!code) return '请输入验证码'
  if (code.length !== len) return `验证码为 ${len} 位`
  return null
}

/** 邮箱格式校验（validator.isEmail）。 */
export function validateEmail(email: string): string | null {
  const v = email.trim()
  if (!v) return '请输入邮箱'
  if (v.length > 128) return '邮箱过长'
  if (!isEmail(v)) return '邮箱格式不正确'
  return null
}

/** 邮件 OTP 位数校验。 */
export function validateOtpCode(code: string, otpLength: number): string | null {
  const len = otpLength > 0 ? otpLength : DEFAULT_AUTH_PUBLIC_POLICY.otpLength
  if (!code) return '请输入邮箱验证码'
  if (code.length !== len) return `邮箱验证码为 ${len} 位`
  return null
}

/** 策略提示文案（改密/注册用）。 */
export function formatPasswordPolicyHint(
  policy: Pick<AuthPublicPolicy, 'minLen' | 'complexity'>,
): string {
  const base = `密码长度至少 ${policy.minLen} 位，不能包含中文`
  return policy.complexity ? `${base}，需同时包含大小写字母、数字和特殊字符` : base
}
