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

import React, { useEffect, useState } from 'react';
import {
  Descriptions,
  Empty,
  Modal,
  Spin,
  Tag,
  Typography,
} from '@douyinfe/semi-ui';
import { ReceiptText } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { API, showError } from '../../helpers';
import { translateInvoiceApiError } from './invoiceError';

const { Text } = Typography;

const TITLE_TYPE_LABELS = {
  personal: '个人',
  company: '企业',
};

const INVOICE_TYPE_LABELS = {
  normal: '普票',
  special: '专票',
};

const STATUS_CONFIG = {
  submitted: { color: 'green', label: '已提交' },
};

const emptyValue = (value) => {
  if (value === undefined || value === null || value === '') {
    return '-';
  }
  return value;
};

const renderStatusTag = (status, t) => {
  const config = STATUS_CONFIG[status] || {
    color: 'grey',
    label: status || '未知',
  };
  return <Tag color={config.color}>{t(config.label)}</Tag>;
};

const InvoiceDetailModal = ({ visible, invoiceId, onClose }) => {
  const { t } = useTranslation();
  const [invoice, setInvoice] = useState(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (!visible) {
      setInvoice(null);
      setLoading(false);
      return;
    }

    if (!invoiceId) {
      setInvoice(null);
      return;
    }

    let ignored = false;
    const loadInvoice = async () => {
      setLoading(true);
      try {
        const res = await API.get(`/api/user/invoices/${invoiceId}`);
        const { success, message, data } = res.data;
        if (ignored) {
          return;
        }
        if (success) {
          setInvoice(data);
        } else {
          setInvoice(null);
          showError(translateInvoiceApiError(message, '加载发票详情失败', t));
        }
      } catch (error) {
        if (!ignored) {
          setInvoice(null);
          const message = error?.response?.data?.message;
          showError(translateInvoiceApiError(message, '加载发票详情失败', t));
        }
      } finally {
        if (!ignored) {
          setLoading(false);
        }
      }
    };

    loadInvoice();
    return () => {
      ignored = true;
    };
  }, [visible, invoiceId, t]);

  const data = invoice
    ? [
        {
          key: t('申请状态'),
          value: renderStatusTag(invoice.status, t),
        },
        {
          key: t('订单号'),
          value: invoice.trade_no ? (
            <Text copyable={{ content: invoice.trade_no }}>
              {invoice.trade_no}
            </Text>
          ) : (
            '-'
          ),
        },
        {
          key: t('发票类型'),
          value: t(
            INVOICE_TYPE_LABELS[invoice.invoice_type] ||
              invoice.invoice_type ||
              '-',
          ),
        },
        {
          key: t('抬头类型'),
          value: t(
            TITLE_TYPE_LABELS[invoice.title_type] || invoice.title_type || '-',
          ),
        },
        {
          key: t('发票抬头'),
          value: emptyValue(invoice.buyer_name),
        },
        {
          key: t('纳税人识别号'),
          value: emptyValue(invoice.tax_id),
        },
        {
          key: t('注册地址'),
          value: emptyValue(invoice.registered_address),
        },
        {
          key: t('注册电话'),
          value: emptyValue(invoice.registered_phone),
        },
        {
          key: t('开户行'),
          value: emptyValue(invoice.bank_name),
        },
        {
          key: t('银行账号'),
          value: emptyValue(invoice.bank_account),
        },
        {
          key: t('接收邮箱'),
          value: emptyValue(invoice.email),
        },
        {
          key: t('备注'),
          value: emptyValue(invoice.remark),
        },
      ]
    : [];

  return (
    <Modal
      title={
        <div className='flex items-center gap-2'>
          <ReceiptText size={18} />
          <span>{t('发票详情')}</span>
        </div>
      }
      visible={visible}
      onCancel={onClose}
      footer={null}
      width={720}
      centered
    >
      {loading ? (
        <div className='flex justify-center py-6'>
          <Spin />
        </div>
      ) : invoice ? (
        <Descriptions data={data} />
      ) : (
        <Empty description={t('暂无发票详情')} />
      )}
    </Modal>
  );
};

export default InvoiceDetailModal;
