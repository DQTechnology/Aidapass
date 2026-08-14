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

import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Button,
  Card,
  Empty,
  Space,
  Table,
  Tag,
  Typography,
} from '@douyinfe/semi-ui';
import {
  IllustrationNoResult,
  IllustrationNoResultDark,
} from '@douyinfe/semi-illustrations';
import { Eye, FileText, ReceiptText } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { API, renderQuota, showError, timestamp2string } from '../../helpers';
import { getCurrencyConfig } from '../../helpers/render';
import InvoiceDetailModal from './InvoiceDetailModal';
import InvoiceRequestModal from './InvoiceRequestModal';
import { translateInvoiceApiError } from './invoiceError';

const { Text, Title } = Typography;

const PAYMENT_METHOD_LABELS = {
  stripe: 'Stripe',
  creem: 'Creem',
  waffo: 'Waffo',
  waffo_pancake: 'Waffo Pancake',
  alipay: '支付宝',
  wxpay: '微信支付',
};

const INVOICE_STATUS_CONFIG = {
  submitted: { color: 'green', label: '已提交' },
};

const formatMoney = (money) => {
  const value = Number(money);
  const { symbol } = getCurrencyConfig();
  return Number.isFinite(value) ? `${symbol}${value.toFixed(2)}` : '-';
};

const formatTime = (timestamp) => {
  const value = Number(timestamp);
  return Number.isFinite(value) && value > 0 ? timestamp2string(value) : '-';
};

const renderInvoiceStatus = (record, t) => {
  if (!record.invoice_applied) {
    return (
      <Tag color='blue' shape='circle'>
        {t('可申请')}
      </Tag>
    );
  }

  const config = INVOICE_STATUS_CONFIG[record.invoice_status] || {
    color: 'grey',
    label: record.invoice_status || '已提交',
  };
  return (
    <Tag color={config.color} shape='circle'>
      {t(config.label)}
    </Tag>
  );
};

const renderPaymentMethod = (method, t) => {
  if (!method) {
    return '-';
  }
  const normalized = method.startsWith?.('waffo:') ? 'waffo' : method;
  return t(PAYMENT_METHOD_LABELS[normalized] || method);
};

const InvoiceManagement = () => {
  const { t } = useTranslation();
  const [loading, setLoading] = useState(false);
  const [rows, setRows] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [requestVisible, setRequestVisible] = useState(false);
  const [detailVisible, setDetailVisible] = useState(false);
  const [selectedTopup, setSelectedTopup] = useState(null);
  const [selectedInvoiceID, setSelectedInvoiceID] = useState(null);

  const loadInvoices = useCallback(async () => {
    setLoading(true);
    try {
      const res = await API.get(
        `/api/user/invoices?p=${page}&page_size=${pageSize}`,
      );
      const { success, message, data } = res.data;
      if (success) {
        setRows(data?.items || []);
        setTotal(data?.total || 0);
      } else {
        showError(translateInvoiceApiError(message, '加载发票列表失败', t));
      }
    } catch (error) {
      const message = error?.response?.data?.message;
      showError(translateInvoiceApiError(message, '加载发票列表失败', t));
    } finally {
      setLoading(false);
    }
  }, [page, pageSize, t]);

  useEffect(() => {
    loadInvoices();
  }, [loadInvoices]);

  const openRequestModal = (record) => {
    setSelectedTopup(record);
    setRequestVisible(true);
  };

  const openDetailModal = (invoiceID) => {
    setSelectedInvoiceID(invoiceID);
    setDetailVisible(true);
  };

  const handleSubmitted = () => {
    loadInvoices();
  };

  const columns = useMemo(
    () => [
      {
        title: t('订单号'),
        dataIndex: 'trade_no',
        key: 'trade_no',
        render: (tradeNo) =>
          tradeNo ? (
            <Text copyable={{ content: tradeNo }}>{tradeNo}</Text>
          ) : (
            '-'
          ),
      },
      {
        title: t('实付金额'),
        dataIndex: 'money',
        key: 'money',
        render: (money) => <Text type='danger'>{formatMoney(money)}</Text>,
      },
      {
        title: t('充值额度'),
        dataIndex: 'amount',
        key: 'amount',
        render: (amount) => (amount ? renderQuota(amount) : '-'),
      },
      {
        title: t('支付方式'),
        dataIndex: 'payment_method',
        key: 'payment_method',
        render: (method) => renderPaymentMethod(method, t),
      },
      {
        title: t('完成时间'),
        dataIndex: 'complete_time',
        key: 'complete_time',
        render: (_time, record) =>
          formatTime(record.complete_time || record.create_time),
      },
      {
        title: t('发票状态'),
        dataIndex: 'invoice_status',
        key: 'invoice_status',
        render: (_status, record) => renderInvoiceStatus(record, t),
      },
      {
        title: t('操作'),
        key: 'action',
        render: (_text, record) =>
          record.invoice_applied ? (
            <Button
              size='small'
              theme='light'
              type='primary'
              icon={<Eye size={14} />}
              onClick={() => openDetailModal(record.invoice_id)}
            >
              {t('查看详情')}
            </Button>
          ) : (
            <Button
              size='small'
              theme='solid'
              type='primary'
              icon={<FileText size={14} />}
              onClick={() => openRequestModal(record)}
            >
              {t('申请开票')}
            </Button>
          ),
      },
    ],
    [t],
  );

  return (
    <div className='w-full max-w-7xl mx-auto relative min-h-screen lg:min-h-0 mt-[60px] px-2'>
      <Card className='!rounded-2xl shadow-sm border-0'>
        <div className='flex flex-wrap items-center justify-between gap-3 mb-4'>
          <Space>
            <ReceiptText size={20} />
            <Title heading={4} className='m-0'>
              {t('发票管理')}
            </Title>
          </Space>
        </div>

        <Table
          columns={columns}
          dataSource={rows}
          loading={loading}
          rowKey='topup_id'
          size='small'
          pagination={{
            currentPage: page,
            pageSize,
            total,
            showSizeChanger: true,
            pageSizeOpts: [10, 20, 50, 100],
            onPageChange: setPage,
            onPageSizeChange: (nextPageSize) => {
              setPageSize(nextPageSize);
              setPage(1);
            },
          }}
          empty={
            <Empty
              image={
                <IllustrationNoResult style={{ width: 150, height: 150 }} />
              }
              darkModeImage={
                <IllustrationNoResultDark style={{ width: 150, height: 150 }} />
              }
              description={t('暂无可开票订单')}
              style={{ padding: 30 }}
            />
          }
        />
      </Card>

      <InvoiceRequestModal
        visible={requestVisible}
        topup={selectedTopup}
        onClose={() => setRequestVisible(false)}
        onSubmitted={handleSubmitted}
      />

      <InvoiceDetailModal
        visible={detailVisible}
        invoiceId={selectedInvoiceID}
        onClose={() => {
          setDetailVisible(false);
          setSelectedInvoiceID(null);
        }}
      />
    </div>
  );
};

export default InvoiceManagement;
