import { DynamicModule, Module } from '@nestjs/common';
import { ExportController } from './export.controller';
import { EXPORT_OPTIONS, ExportOptions } from './export.options';

@Module({})
export class ExportModule {
  static register(options: ExportOptions): DynamicModule {
    return {
      module: ExportModule,
      controllers: [ExportController],
      providers: [{ provide: EXPORT_OPTIONS, useValue: options }],
    };
  }
}
