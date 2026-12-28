import { Controller, Get } from '@nestjs/common';

// Test code: the route below is not part of the API.
@Controller('fake-orders')
class FakeOrdersController {
  @Get()
  fake(): string {
    return 'fake';
  }
}

describe('OrdersController', () => {
  it('is replaced by a fake', () => {
    expect(new FakeOrdersController().fake()).toBe('fake');
  });
});
