import { Controller, Get } from '@nestjs/common';

@Controller({ path: 'reports', version: process.env.REPORT_VERSION })
export class ReportsController {
  @Get()
  list(): string[] {
    return [];
  }
}
