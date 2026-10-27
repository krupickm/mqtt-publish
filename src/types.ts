import { DataSourceJsonData } from '@grafana/data';
import { DataQuery } from '@grafana/schema';

/**
 * The plugin is write-only and has no query editor; the type exists only
 * because DataSourcePlugin needs a query type parameter.
 */
export interface MqttQuery extends DataQuery {}

/**
 * Plain connection options. Keys must match the Go `Options` json tags in pkg/mqtt/client.go.
 */
export interface MqttDataSourceOptions extends DataSourceJsonData {
  uri?: string;
  clientID?: string;
  username?: string;
  tlsSkipVerify?: boolean;
}

/**
 * Secrets, stored in secureJsonData and never sent back to the frontend.
 */
export interface MqttSecureJsonData {
  password?: string;
  tlsCACert?: string;
  tlsClientCert?: string;
  tlsClientKey?: string;
}
