import { Controller, Post } from '@nestjs/common';

// Test code: the route below is not part of the API.
@Controller('test-reset')
class ResetController {
  @Post()
  reset(): void {}
}

describe('shop', () => {
  it('declares a reset route for tests', () => {
    expect(ResetController).toBeDefined();
  });
});
