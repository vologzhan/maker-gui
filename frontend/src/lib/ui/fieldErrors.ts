import { TEXT } from '../dictionary'
import { HttpError, type FieldError } from '../../api/http'

export function fieldMessage(errors: FieldError[], name: string): string {
  return errors.find((e) => e.name === name)?.message ?? ''
}

export function errorsOf(error: unknown): FieldError[] {
  return error instanceof HttpError ? error.errors : []
}

export function messageText(message: string): string {
  return message === 'required' ? TEXT.notFilled : message
}

export function hasConfirm(errors: { name: string; message?: string; confirm?: boolean }[], name: string): boolean {
  return errors.some((e) => e.name === name && e.confirm === true)
}
