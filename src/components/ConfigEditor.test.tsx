import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';
import { DataSourceSettings } from '@grafana/data';
import { ConfigEditor } from './ConfigEditor';
import { MqttDataSourceOptions, MqttSecureJsonData } from '../types';

function setup(overrides: Partial<DataSourceSettings<MqttDataSourceOptions, MqttSecureJsonData>> = {}) {
  const onOptionsChange = jest.fn();
  const options = {
    id: 1,
    uid: 'mqtt',
    name: 'MQTT',
    type: 'krupicka-mqttpublish-datasource',
    jsonData: {},
    secureJsonFields: {},
    secureJsonData: {},
    ...overrides,
  } as DataSourceSettings<MqttDataSourceOptions, MqttSecureJsonData>;
  render(<ConfigEditor options={options} onOptionsChange={onOptionsChange} />);
  return onOptionsChange;
}

describe('ConfigEditor', () => {
  it('renders the connection fields', () => {
    setup();
    for (const label of ['URI', 'Client ID', 'Username', 'Password', 'Skip verification', 'CA certificate']) {
      expect(screen.getByLabelText(label)).toBeInTheDocument();
    }
  });

  it('writes the URI to jsonData', () => {
    const onOptionsChange = setup();
    fireEvent.change(screen.getByLabelText('URI'), { target: { value: 'tcp://broker:1883' } });
    expect(onOptionsChange).toHaveBeenCalledWith(
      expect.objectContaining({ jsonData: expect.objectContaining({ uri: 'tcp://broker:1883' }) })
    );
  });

  it('writes the password to secureJsonData', () => {
    const onOptionsChange = setup();
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 's3cret' } });
    expect(onOptionsChange).toHaveBeenCalledWith(
      expect.objectContaining({ secureJsonData: expect.objectContaining({ password: 's3cret' }) })
    );
  });

  it('renders the publish settings without writing defaults', () => {
    const onOptionsChange = setup();
    for (const label of [
      'Default QoS',
      'Default retain',
      'Topic filters',
      'Minimum role',
      'Allowed users',
      'Max payload',
      'Publish timeout',
      'Log payloads',
    ]) {
      expect(screen.getByText(label)).toBeInTheDocument();
    }
    expect(screen.getByLabelText('Max payload')).toHaveValue(4096);
    expect(screen.getByLabelText('Publish timeout')).toHaveValue(5000);
    expect(onOptionsChange).not.toHaveBeenCalled();
  });

  it('writes QoS as a number', () => {
    const onOptionsChange = setup();
    fireEvent.click(screen.getByLabelText('2'));
    expect(onOptionsChange).toHaveBeenCalledWith(
      expect.objectContaining({ jsonData: expect.objectContaining({ qos: 2 }) })
    );
  });

  it('writes the minimum role as a string', () => {
    const onOptionsChange = setup();
    fireEvent.click(screen.getByLabelText('Admin'));
    expect(onOptionsChange).toHaveBeenCalledWith(
      expect.objectContaining({ jsonData: expect.objectContaining({ minRole: 'Admin' }) })
    );
  });

  it('toggles retain', () => {
    const onOptionsChange = setup();
    fireEvent.click(screen.getByLabelText('Default retain'));
    expect(onOptionsChange).toHaveBeenCalledWith(
      expect.objectContaining({ jsonData: expect.objectContaining({ retain: true }) })
    );
  });

  it('adds a topic filter to topicFilters', () => {
    const onOptionsChange = setup({ jsonData: { topicFilters: ['a/+/set'] } });
    const input = screen.getByPlaceholderText('Add a topic filter');
    fireEvent.change(input, { target: { value: '+/+/+/set' } });
    fireEvent.keyDown(input, { key: 'Enter' });
    expect(onOptionsChange).toHaveBeenCalledWith(
      expect.objectContaining({ jsonData: { topicFilters: ['a/+/set', '+/+/+/set'] } })
    );
  });

  it('writes numeric limits as numbers and ignores empty input', () => {
    const onOptionsChange = setup();
    fireEvent.change(screen.getByLabelText('Max payload'), { target: { value: '1024' } });
    expect(onOptionsChange).toHaveBeenCalledWith(
      expect.objectContaining({ jsonData: expect.objectContaining({ maxPayloadBytes: 1024 }) })
    );
    onOptionsChange.mockClear();
    fireEvent.change(screen.getByLabelText('Publish timeout'), { target: { value: '' } });
    expect(onOptionsChange).not.toHaveBeenCalled();
  });
});
