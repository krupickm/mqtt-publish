import React, { ChangeEvent } from 'react';
import {
  InlineField,
  InlineSwitch,
  Input,
  RadioButtonGroup,
  SecretInput,
  SecretTextArea,
  TagsInput,
  FieldSet,
} from '@grafana/ui';
import { DataSourcePluginOptionsEditorProps } from '@grafana/data';
import { MqttDataSourceOptions, MqttSecureJsonData } from '../types';

interface Props extends DataSourcePluginOptionsEditorProps<MqttDataSourceOptions, MqttSecureJsonData> {}

const LABEL_WIDTH = 18;

const QOS_OPTIONS = [
  { label: '0', value: 0 },
  { label: '1', value: 1 },
  { label: '2', value: 2 },
];

const ROLE_OPTIONS = [
  { label: 'Viewer', value: 'Viewer' },
  { label: 'Editor', value: 'Editor' },
  { label: 'Admin', value: 'Admin' },
];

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

  // Publish keys are written only when the user changes them; the backend applies defaults for absent keys.
  const setJson = (patch: Partial<MqttDataSourceOptions>) => {
    onOptionsChange({ ...options, jsonData: { ...jsonData, ...patch } });
  };

  const onNumberChange = (key: 'maxPayloadBytes' | 'publishTimeoutMs') => (event: ChangeEvent<HTMLInputElement>) => {
    const n = Number(event.target.value);
    if (event.target.value !== '' && !Number.isNaN(n)) {
      setJson({ [key]: n });
    }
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

      <FieldSet label="Publish settings">
        <InlineField label="Default QoS"
          labelWidth={LABEL_WIDTH}
          tooltip="MQTT quality of service used unless a request overrides it with ?qos=0|1|2">
          <RadioButtonGroup
            id="config-editor-qos"
            options={QOS_OPTIONS}
            value={jsonData.qos ?? 1}
            onChange={(qos) => setJson({ qos })}
          />
        </InlineField>
        <InlineField label="Default retain"
          labelWidth={LABEL_WIDTH}
          tooltip="Retain flag used unless a request overrides it with ?retain=true|false">
          <InlineSwitch
            id="config-editor-retain"
            value={jsonData.retain ?? false}
            onChange={(event) => setJson({ retain: event.currentTarget.checked })}
          />
        </InlineField>
        <InlineField
          label="Topic filters"
          labelWidth={LABEL_WIDTH}
          tooltip="MQTT topic filters that may be published to, e.g. +/+/+/set. Empty means nothing can be published (deny by default)."
        >
          <TagsInput
            id="config-editor-topic-filters"
            tags={jsonData.topicFilters ?? []}
            onChange={(topicFilters) => setJson({ topicFilters })}
            placeholder="Add a topic filter"
          />
        </InlineField>
        <InlineField
          label="Minimum role"
          labelWidth={LABEL_WIDTH}
          tooltip="Lowest Grafana organization role allowed to publish"
        >
          <RadioButtonGroup
            id="config-editor-min-role"
            options={ROLE_OPTIONS}
            value={jsonData.minRole ?? 'Editor'}
            onChange={(minRole) => setJson({ minRole })}
          />
        </InlineField>
        <InlineField
          label="Allowed users"
          labelWidth={LABEL_WIDTH}
          tooltip="Grafana logins allowed to publish. Empty means anyone with the minimum role."
        >
          <TagsInput
            id="config-editor-allowed-users"
            tags={jsonData.allowedUsers ?? []}
            onChange={(allowedUsers) => setJson({ allowedUsers })}
            placeholder="Add a login"
          />
        </InlineField>
        <InlineField label="Max payload" labelWidth={LABEL_WIDTH} tooltip="Maximum payload size in bytes">
          <Input
            id="config-editor-max-payload"
            type="number"
            value={jsonData.maxPayloadBytes ?? 4096}
            onChange={onNumberChange('maxPayloadBytes')}
            width={20}
          />
        </InlineField>
        <InlineField
          label="Publish timeout"
          labelWidth={LABEL_WIDTH}
          tooltip="Milliseconds to wait for the broker's acknowledgement"
        >
          <Input
            id="config-editor-publish-timeout"
            type="number"
            value={jsonData.publishTimeoutMs ?? 5000}
            onChange={onNumberChange('publishTimeoutMs')}
            width={20}
          />
        </InlineField>
        <InlineField
          label="Log payloads"
          labelWidth={LABEL_WIDTH}
          tooltip="Include the payload in logs, truncated to 256 bytes"
        >
          <InlineSwitch
            id="config-editor-log-payload"
            value={jsonData.logPayload ?? true}
            onChange={(event) => setJson({ logPayload: event.currentTarget.checked })}
          />
        </InlineField>
      </FieldSet>
    </>
  );
}
