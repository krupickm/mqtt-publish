import React, { ChangeEvent } from 'react';
import { InlineField, InlineSwitch, Input, SecretInput, SecretTextArea, FieldSet } from '@grafana/ui';
import { DataSourcePluginOptionsEditorProps } from '@grafana/data';
import { MqttDataSourceOptions, MqttSecureJsonData } from '../types';

interface Props extends DataSourcePluginOptionsEditorProps<MqttDataSourceOptions, MqttSecureJsonData> {}

const LABEL_WIDTH = 18;

export function ConfigEditor(props: Props) {
  const { onOptionsChange, options } = props;
  const { jsonData, secureJsonFields, secureJsonData } = options;

  const onJsonChange = (key: 'uri' | 'clientID' | 'username') => (event: ChangeEvent<HTMLInputElement>) => {
    onOptionsChange({
      ...options,
      jsonData: { ...jsonData, [key]: event.target.value },
    });
  };

  const onSkipVerifyChange = (event: ChangeEvent<HTMLInputElement>) => {
    onOptionsChange({
      ...options,
      jsonData: { ...jsonData, tlsSkipVerify: event.currentTarget.checked },
    });
  };

  const onSecureChange =
    (key: keyof MqttSecureJsonData) => (event: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
      onOptionsChange({
        ...options,
        secureJsonData: { ...secureJsonData, [key]: event.target.value },
      });
    };

  const onSecureReset = (key: keyof MqttSecureJsonData) => () => {
    onOptionsChange({
      ...options,
      secureJsonFields: { ...secureJsonFields, [key]: false },
      secureJsonData: { ...secureJsonData, [key]: '' },
    });
  };

  return (
    <>
      <FieldSet label="Connection">
        <InlineField
          label="URI"
          labelWidth={LABEL_WIDTH}
          tooltip="Broker address, e.g. tcp://broker:1883 or ssl://broker:8883"
        >
          <Input
            id="config-editor-uri"
            value={jsonData.uri ?? ''}
            onChange={onJsonChange('uri')}
            placeholder="tcp://broker:1883"
            width={40}
          />
        </InlineField>
        <InlineField
          label="Client ID"
          labelWidth={LABEL_WIDTH}
          tooltip="MQTT client identifier; must be unique per broker"
        >
          <Input
            id="config-editor-client-id"
            value={jsonData.clientID ?? ''}
            onChange={onJsonChange('clientID')}
            placeholder="grafana-mqtt-publish"
            width={40}
          />
        </InlineField>
        <InlineField label="Username" labelWidth={LABEL_WIDTH}>
          <Input
            id="config-editor-username"
            value={jsonData.username ?? ''}
            onChange={onJsonChange('username')}
            placeholder="Optional"
            width={40}
          />
        </InlineField>
        <InlineField label="Password" labelWidth={LABEL_WIDTH}>
          <SecretInput
            id="config-editor-password"
            isConfigured={Boolean(secureJsonFields?.password)}
            value={secureJsonData?.password ?? ''}
            placeholder="Optional"
            width={40}
            onReset={onSecureReset('password')}
            onChange={onSecureChange('password')}
          />
        </InlineField>
      </FieldSet>

      <FieldSet label="TLS">
        <InlineField
          label="Skip verification"
          labelWidth={LABEL_WIDTH}
          tooltip="Do not verify the broker certificate. Insecure; for testing only."
        >
          <InlineSwitch
            id="config-editor-tls-skip-verify"
            value={jsonData.tlsSkipVerify ?? false}
            onChange={onSkipVerifyChange}
          />
        </InlineField>
        <InlineField
          label="CA certificate"
          labelWidth={LABEL_WIDTH}
          tooltip="PEM-encoded CA certificate used to verify the broker"
        >
          <SecretTextArea
            id="config-editor-tls-ca-cert"
            isConfigured={Boolean(secureJsonFields?.tlsCACert)}
            value={secureJsonData?.tlsCACert ?? ''}
            placeholder="Begins with -----BEGIN CERTIFICATE-----"
            cols={45}
            rows={6}
            onReset={onSecureReset('tlsCACert')}
            onChange={onSecureChange('tlsCACert')}
          />
        </InlineField>
        <InlineField
          label="Client certificate"
          labelWidth={LABEL_WIDTH}
          tooltip="PEM-encoded client certificate for mutual TLS"
        >
          <SecretTextArea
            id="config-editor-tls-client-cert"
            isConfigured={Boolean(secureJsonFields?.tlsClientCert)}
            value={secureJsonData?.tlsClientCert ?? ''}
            placeholder="Begins with -----BEGIN CERTIFICATE-----"
            cols={45}
            rows={6}
            onReset={onSecureReset('tlsClientCert')}
            onChange={onSecureChange('tlsClientCert')}
          />
        </InlineField>
        <InlineField
          label="Client key"
          labelWidth={LABEL_WIDTH}
          tooltip="PEM-encoded client private key for mutual TLS"
        >
          <SecretTextArea
            id="config-editor-tls-client-key"
            isConfigured={Boolean(secureJsonFields?.tlsClientKey)}
            value={secureJsonData?.tlsClientKey ?? ''}
            placeholder="Begins with -----BEGIN RSA PRIVATE KEY-----"
            cols={45}
            rows={6}
            onReset={onSecureReset('tlsClientKey')}
            onChange={onSecureChange('tlsClientKey')}
          />
        </InlineField>
      </FieldSet>
    </>
  );
}
