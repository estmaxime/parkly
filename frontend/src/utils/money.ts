export function sanitizeMoneyInput(value: string): string {
  const normalizedValue = value.replace(/,/g, '.');
  const [integerPart, ...fractionParts] = normalizedValue.split('.');
  const integerDigits = integerPart.replace(/\D/g, '');
  const fractionDigits = fractionParts.join('').replace(/\D/g, '').slice(0, 2);

  if (fractionParts.length === 0) {
    return integerDigits;
  }

  return `${integerDigits}.${fractionDigits}`;
}
