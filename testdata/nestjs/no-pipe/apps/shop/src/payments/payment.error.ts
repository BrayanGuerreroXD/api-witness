export class PaymentError extends Error {
  constructor(readonly status: number) {
    super('payment refused');
  }
}
