import { NestFactory } from '@nestjs/core';
import { DocumentBuilder, SwaggerModule } from '@nestjs/swagger';
import { AppModule } from './app.module';
import { loadEnvironmentConfiguration } from './configurations/environment.config';

async function bootstrap() {
  const environment = loadEnvironmentConfiguration();
  const app = await NestFactory.create(AppModule);

  const config = new DocumentBuilder()
    .setTitle('SupplierTrust API')
    .setDescription(
      'SupplierTrust blockchain management and supplier verification APIs',
    )
    .setVersion('1.0')
    .build();

  if (environment.application.nodeEnv !== 'production') {
    const document = SwaggerModule.createDocument(app, config);
    SwaggerModule.setup('api/docs', app, document);
  }

  await app.listen(environment.application.port);
}
void bootstrap();
