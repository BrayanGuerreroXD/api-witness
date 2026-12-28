import 'reflect-metadata';
import { NestFactory } from '@nestjs/core';
import { AdminModule } from './admin.module';

async function bootstrap(): Promise<void> {
  const app = await NestFactory.create(AdminModule);
  app.setGlobalPrefix('api');
  await app.listen(process.env.PORT ?? 8081);
}

void bootstrap();
