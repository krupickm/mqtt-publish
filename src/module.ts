import { DataSourcePlugin } from '@grafana/data';
import { DataSource } from './datasource';
import { ConfigEditor } from './components/ConfigEditor';
import { MqttQuery, MqttDataSourceOptions } from './types';

export const plugin = new DataSourcePlugin<DataSource, MqttQuery, MqttDataSourceOptions>(DataSource).setConfigEditor(
  ConfigEditor
);
