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
});
