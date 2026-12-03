import { DataSource } from 'typeorm';
import { databaseOptions } from './postgres.config';

export default new DataSource(databaseOptions());
