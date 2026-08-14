/*
Copyright (C) 2025 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/

import React, { useMemo } from 'react';
import { Button, Empty, Modal, Typography } from '@douyinfe/semi-ui';
import { IconCopy } from '@douyinfe/semi-icons';
import {
  copy,
  showError,
  showSuccess,
  timestamp2string,
} from '../../../../helpers';

const { Text } = Typography;

const RawInputModal = ({
  showRawInputModal,
  setShowRawInputModal,
  rawInputLoading,
  rawInputData,
  t,
}) => {
  const payloadText = useMemo(() => {
    if (
      !rawInputData ||
      rawInputData.payload === undefined ||
      rawInputData.payload === null
    ) {
      return '';
    }
    if (typeof rawInputData.payload === 'string') {
      return rawInputData.payload;
    }
    try {
      return JSON.stringify(rawInputData.payload, null, 2);
    } catch (error) {
      return String(rawInputData.payload);
    }
  }, [rawInputData]);

  const copyPayload = async () => {
    if (!payloadText) {
      return;
    }
    if (await copy(payloadText)) {
      showSuccess(t('原始输入已复制'));
      return;
    }
    showError(t('无法复制到剪贴板，请手动复制'));
  };

  return (
    <Modal
      title={t('原始输入')}
      visible={showRawInputModal}
      onCancel={() => setShowRawInputModal(false)}
      footer={null}
      centered
      closable
      maskClosable
      width={820}
    >
      <div style={{ padding: '8px 20px 20px' }}>
        {rawInputData ? (
          <>
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))',
                gap: 12,
                marginBottom: 16,
              }}
            >
              <div>
                <Text type='tertiary' size='small'>
                  {t('Request ID')}
                </Text>
                <div style={{ fontWeight: 600, wordBreak: 'break-all' }}>
                  {rawInputData.request_id || '-'}
                </div>
              </div>
              <div>
                <Text type='tertiary' size='small'>
                  {t('捕获状态')}
                </Text>
                <div style={{ fontWeight: 600 }}>
                  {rawInputData.capture_status || '-'}
                </div>
              </div>
              <div>
                <Text type='tertiary' size='small'>
                  {t('请求路径')}
                </Text>
                <div style={{ fontWeight: 600, wordBreak: 'break-all' }}>
                  {rawInputData.request_path || '-'}
                </div>
              </div>
              <div>
                <Text type='tertiary' size='small'>
                  {t('请求模型')}
                </Text>
                <div style={{ fontWeight: 600 }}>
                  {rawInputData.requested_model_name || '-'}
                </div>
              </div>
              <div>
                <Text type='tertiary' size='small'>
                  {t('最终模型')}
                </Text>
                <div style={{ fontWeight: 600 }}>
                  {rawInputData.final_model_name || '-'}
                </div>
              </div>
              <div>
                <Text type='tertiary' size='small'>
                  {t('载荷大小')}
                </Text>
                <div style={{ fontWeight: 600 }}>
                  {rawInputData.payload_size ?? '-'}
                </div>
              </div>
              <div>
                <Text type='tertiary' size='small'>
                  {t('创建时间')}
                </Text>
                <div style={{ fontWeight: 600 }}>
                  {rawInputData.created_at
                    ? timestamp2string(rawInputData.created_at)
                    : '-'}
                </div>
              </div>
              <div>
                <Text type='tertiary' size='small'>
                  {t('失败原因')}
                </Text>
                <div style={{ fontWeight: 600, wordBreak: 'break-word' }}>
                  {rawInputData.failure_reason || '-'}
                </div>
              </div>
            </div>

            <div
              style={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                marginBottom: 10,
              }}
            >
              <Text style={{ fontWeight: 600 }}>{t('Payload')}</Text>
              <Button
                icon={<IconCopy />}
                theme='borderless'
                type='tertiary'
                size='small'
                onClick={copyPayload}
                disabled={!payloadText}
              >
                {t('复制')}
              </Button>
            </div>

            {payloadText ? (
              <pre
                style={{
                  margin: 0,
                  maxHeight: '52vh',
                  overflow: 'auto',
                  padding: 16,
                  borderRadius: 12,
                  border: '1px solid var(--semi-color-border)',
                  background: 'var(--semi-color-fill-0)',
                  fontFamily:
                    'ui-monospace, SFMono-Regular, SF Mono, Menlo, Consolas, monospace',
                  fontSize: 12,
                  lineHeight: 1.6,
                  whiteSpace: 'pre-wrap',
                  wordBreak: 'break-word',
                }}
              >
                {payloadText}
              </pre>
            ) : (
              <Empty
                description={t('当前记录没有可展示的原始输入')}
                style={{ padding: '24px 0 8px' }}
              />
            )}
          </>
        ) : (
          <Empty
            loading={rawInputLoading}
            description={t('暂无原始输入数据')}
            style={{ padding: '40px 0 24px' }}
          />
        )}
      </div>
    </Modal>
  );
};

export default RawInputModal;
