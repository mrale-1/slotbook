function formatPhone(raw: string) {
  const digits = raw.replace(/\D/g, '')
  const international = raw.trimStart().startsWith('+')
  if (international && !digits.startsWith('7')) return '+' + digits.slice(0, 15)
  if (!digits) return ''

  // Pasted ten-digit numbers are local, even when the area code starts with 7 or 8.
  const prefixed = international || (digits.length !== 10 && /^[78]/.test(digits))
  const number = digits.slice(prefixed ? 1 : 0).slice(0, 10)
  let result = '+7'
  if (number) result += ' (' + number.slice(0, 3)
  if (number.length > 3) result += ') ' + number.slice(3, 6)
  if (number.length > 6) result += '-' + number.slice(6, 8)
  if (number.length > 8) result += '-' + number.slice(8)
  return result
}

export function maskPhone(input: HTMLInputElement, inputType: string) {
  const raw = input.value
  const formatted = formatPhone(raw)
  if (raw === formatted) return formatted

  // Keep the same digits to the right of the caret when editing inside the mask.
  let right = raw.slice(input.selectionStart ?? raw.length).replace(/\D/g, '').length
  let caret = formatted.length
  while (right && caret) {
    if (/\d/.test(formatted[--caret])) right--
  }
  if (inputType === 'deleteContentBackward') {
    while (caret && /\D/.test(formatted[caret - 1])) caret--
  }
  input.value = formatted
  input.setSelectionRange(caret, caret)
  return formatted
}
