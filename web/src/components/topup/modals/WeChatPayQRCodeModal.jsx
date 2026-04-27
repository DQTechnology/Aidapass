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

import React, { useEffect, useRef } from 'react';
import { Button, Card, Modal, Typography } from '@douyinfe/semi-ui';
import { QRCodeSVG } from 'qrcode.react';

import { API } from '../../../helpers';
import { timestamp2string } from '../../../helpers/utils';
import { startPaymentStatusPolling } from '../../../helpers/paymentStatusPolling';

const { Text, Paragraph } = Typography;

const WeChatPayQRCodeModal = ({
  t,
  visible,
  payData,
  onCancel,
  fetchStatus,
  onSuccess,
  onFailed,
  onExpired,
}) => {
  const latestRef = useRef({
    fetchStatus,
    onCancel,
    onSuccess,
    onFailed,
    onExpired,
    payData,
  });

  latestRef.current = {
    fetchStatus,
    onCancel,
    onSuccess,
    onFailed,
    onExpired,
    payData,
  };

  useEffect(() => {
    if (!visible || !payData?.trade_no) {
      return undefined;
    }

    const stopPolling = startPaymentStatusPolling({
      fetchStatus: async () => {
        const currentFetchStatus = latestRef.current.fetchStatus;
        if (currentFetchStatus) {
          return currentFetchStatus();
        }

        const tradeNo = latestRef.current.payData?.trade_no;
        if (!tradeNo) {
          return null;
        }

        const res = await API.get(
          `/api/user/pay/status?trade_no=${encodeURIComponent(tradeNo)}`,
        );
        return res.data?.data?.status || null;
      },
      onSuccess: () => {
        const { onSuccess, onCancel, payData } = latestRef.current;
        onSuccess?.(payData);
        onCancel?.();
      },
      onFailed: () => {
        const { onFailed, onCancel, payData } = latestRef.current;
        onFailed?.(payData);
        onCancel?.();
      },
      onExpired: () => {
        const { onExpired, onCancel, payData } = latestRef.current;
        onExpired?.(payData);
        onCancel?.();
      },
      intervalMs: (payData.poll_interval_seconds || 3) * 1000,
    });

    return stopPolling;
  }, [payData?.poll_interval_seconds, payData?.trade_no, visible]);

  return (
    <Modal
      title={t('微信支付')}
      visible={visible}
      onCancel={onCancel}
      footer={<Button onClick={onCancel}>{t('关闭')}</Button>}
      maskClosable={false}
      centered
      width={420}
    >
      <div className='space-y-4'>
        <Paragraph type='secondary'>
          {t('请使用微信扫描下方二维码完成支付。')}
        </Paragraph>

        <Card className='!rounded-xl !border-0 bg-slate-50'>
          <div className='flex justify-center'>
            {payData?.code_url ? (
              <div className='rounded-xl bg-white p-4 shadow-sm'>
                <QRCodeSVG value={payData.code_url} size={220} />
              </div>
            ) : (
              <Text type='danger'>{t('二维码加载失败')}</Text>
            )}
          </div>
        </Card>

        <Card className='!rounded-xl !border-0 bg-slate-50'>
          <div className='space-y-3'>
            <div className='flex items-center justify-between gap-4'>
              <Text strong>{t('订单号')}</Text>
              <Text copyable>{payData?.trade_no || '-'}</Text>
            </div>
            <div className='flex items-center justify-between gap-4'>
              <Text strong>{t('过期时间')}</Text>
              <Text>
                {payData?.expire_at ? timestamp2string(payData.expire_at) : '-'}
              </Text>
            </div>
          </div>
        </Card>
      </div>
    </Modal>
  );
};

export default WeChatPayQRCodeModal;
