import { Controller, Get, Inject } from '@nestjs/common';
import { EXPORT_OPTIONS, ExportOptions } from './export.options';

@Controller('exports')
export class ExportController {
  constructor(@Inject(EXPORT_OPTIONS) private readonly options: ExportOptions) {}

  @Get()
  formats(): string[] {
    return [this.options.format];
  }
}
