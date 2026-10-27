import { test, expect } from '@grafana/plugin-e2e';
import { MqttDataSourceOptions, MqttSecureJsonData } from '../src/types';

test('smoke: should render config editor', async ({ createDataSourceConfigPage, readProvisionedDataSource, page }) => {
  const ds = await readProvisionedDataSource({ fileName: 'mqtt-write.yaml' });
  await createDataSourceConfigPage({ type: ds.type });
  await expect(page.getByLabel('URI')).toBeVisible();
});

test('"Save & test" should be successful when configuration is valid', async ({
  createDataSourceConfigPage,
  readProvisionedDataSource,
  page,
}) => {
  const ds = await readProvisionedDataSource<MqttDataSourceOptions, MqttSecureJsonData>({
    fileName: 'mqtt-write.yaml',
  });
  const configPage = await createDataSourceConfigPage({ type: ds.type });
  await page.getByRole('textbox', { name: 'URI' }).fill(ds.jsonData.uri ?? '');
  await page.getByRole('textbox', { name: 'Client ID' }).fill(ds.jsonData.clientID ?? '');
  await expect(configPage.saveAndTest()).toBeOK();
});

// TODO(WP2.x): assert the exact health-check error text once the backend message is final.
test('"Save & test" should fail when the URI is missing', async ({
  createDataSourceConfigPage,
  readProvisionedDataSource,
  page,
}) => {
  const ds = await readProvisionedDataSource<MqttDataSourceOptions, MqttSecureJsonData>({
    fileName: 'mqtt-write.yaml',
  });
  const configPage = await createDataSourceConfigPage({ type: ds.type });
  await page.getByRole('textbox', { name: 'Client ID' }).fill(ds.jsonData.clientID ?? '');
  await expect(configPage.saveAndTest()).not.toBeOK();
});
