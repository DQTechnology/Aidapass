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

import React, { useEffect, useRef, useState } from 'react';
import {
  Button,
  Descriptions,
  Form,
  Modal,
  Radio,
  Space,
  Spin,
  Typography,
} from '@douyinfe/semi-ui';
import { ReceiptText } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { API, renderQuota, showError, showSuccess } from '../../helpers';
import { getCurrencyConfig } from '../../helpers/render';
import { translateInvoiceApiError } from './invoiceError';

const { Text } = Typography;

const TITLE_TYPE_PERSONAL = 'personal';
const TITLE_TYPE_COMPANY = 'company';
const INVOICE_TYPE_NORMAL = 'normal';
const INVOICE_TYPE_SPECIAL = 'special';
const FORM_LABEL_POSITION = 'left';

const COMPANY_ONLY_FIELDS = [
  'tax_id',
  'registered_address',
  'registered_phone',
  'bank_name',
  'bank_account',
];

const getInitialValues = () => ({
  title_type: TITLE_TYPE_PERSONAL,
  invoice_type: INVOICE_TYPE_NORMAL,
  buyer_name: '',
  tax_id: '',
  registered_address: '',
  registered_phone: '',
  bank_name: '',
  bank_account: '',
  email: '',
  remark: '',
});

const trimValue = (value) => (typeof value === 'string' ? value.trim() : '');

const formatMoney = (money) => {
  const value = Number(money);
  const { symbol } = getCurrencyConfig();
  return Number.isFinite(value) ? `${symbol}${value.toFixed(2)}` : '-';
};

const emailRule = (t) => ({
  validator: (_rule, value) => {
    const email = trimValue(value);
    if (!email) {
      return Promise.resolve();
    }
    const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    return emailPattern.test(email)
      ? Promise.resolve()
      : Promise.reject(t('接收邮箱格式不正确'));
  },
});

const requiredRule = (t, message) => [{ required: true, message: t(message) }];

const InvoiceRequestModal = ({ visible, topup, onClose, onSubmitted }) => {
  const { t } = useTranslation();
  const formApiRef = useRef(null);
  const [submitting, setSubmitting] = useState(false);
  const [titleType, setTitleType] = useState(TITLE_TYPE_PERSONAL);
  const [invoiceType, setInvoiceType] = useState(INVOICE_TYPE_NORMAL);

  const isCompany = titleType === TITLE_TYPE_COMPANY;
  const isCompanySpecial =
    titleType === TITLE_TYPE_COMPANY && invoiceType === INVOICE_TYPE_SPECIAL;

  useEffect(() => {
    if (!visible) {
      return;
    }
    setTitleType(TITLE_TYPE_PERSONAL);
    setInvoiceType(INVOICE_TYPE_NORMAL);
    formApiRef.current?.setValues(getInitialValues());
  }, [visible, topup?.topup_id]);

  const clearCompanyFields = () => {
    COMPANY_ONLY_FIELDS.forEach((field) => {
      formApiRef.current?.setValue(field, '');
    });
  };

  const handleTitleTypeChange = (value) => {
    setTitleType(value);
    formApiRef.current?.setValue('title_type', value);

    if (value === TITLE_TYPE_PERSONAL) {
      setInvoiceType(INVOICE_TYPE_NORMAL);
      formApiRef.current?.setValue('invoice_type', INVOICE_TYPE_NORMAL);
      clearCompanyFields();
    }
  };

  const handleInvoiceTypeChange = (value) => {
    if (titleType === TITLE_TYPE_PERSONAL && value === INVOICE_TYPE_SPECIAL) {
      setInvoiceType(INVOICE_TYPE_NORMAL);
      formApiRef.current?.setValue('invoice_type', INVOICE_TYPE_NORMAL);
      return;
    }

    setInvoiceType(value);
    formApiRef.current?.setValue('invoice_type', value);
  };

  const buildPayload = (values) => {
    const payload = {
      topup_id: topup?.topup_id,
      title_type: titleType,
      invoice_type: invoiceType,
      buyer_name: trimValue(values.buyer_name),
      email: trimValue(values.email),
      remark: trimValue(values.remark),
    };

    if (titleType === TITLE_TYPE_COMPANY) {
      COMPANY_ONLY_FIELDS.forEach((field) => {
        payload[field] = trimValue(values[field]);
      });
    }

    return payload;
  };

  const submit = async (values) => {
    if (!topup?.topup_id) {
      showError(t('充值订单无效'));
      return;
    }

    setSubmitting(true);
    try {
      const res = await API.post('/api/user/invoices', buildPayload(values));
      const { success, message } = res.data;
      if (success) {
        showSuccess(t('发票申请已提交'));
        onSubmitted?.();
        onClose?.();
      } else {
        showError(translateInvoiceApiError(message, '提交发票申请失败', t));
      }
    } catch (error) {
      const message = error?.response?.data?.message;
      showError(translateInvoiceApiError(message, '提交发票申请失败', t));
    } finally {
      setSubmitting(false);
    }
  };

  const handleSubmitFail = (errors) => {
    const first = Object.values(errors)[0];
    if (first) {
      showError(Array.isArray(first) ? first[0] : first);
    }
    formApiRef.current?.scrollToError();
  };

  const orderInfo = [
    {
      key: t('订单号'),
      value: topup?.trade_no ? (
        <Text copyable={{ content: topup.trade_no }}>{topup.trade_no}</Text>
      ) : (
        '-'
      ),
    },
    {
      key: t('实付金额'),
      value: <Text type='danger'>{formatMoney(topup?.money)}</Text>,
    },
    {
      key: t('充值额度'),
      value: topup?.amount ? renderQuota(topup.amount) : '-',
    },
  ];

  return (
    <Modal
      title={
        <div className='flex items-center gap-2'>
          <ReceiptText size={18} />
          <span>{t('申请开票')}</span>
        </div>
      }
      visible={visible}
      onCancel={onClose}
      onOk={() => formApiRef.current?.submitForm()}
      okText={t('提交申请')}
      cancelText={t('取消')}
      confirmLoading={submitting}
      maskClosable={false}
      width={720}
      centered
    >
      <Spin spinning={submitting}>
        <Space vertical style={{ width: '100%' }} spacing={16}>
          <Descriptions data={orderInfo} />

          <Form
            initValues={getInitialValues()}
            getFormApi={(api) => (formApiRef.current = api)}
            onSubmit={submit}
            onSubmitFail={handleSubmitFail}
            labelPosition={FORM_LABEL_POSITION}
            labelWidth={120}
          >
            <Form.RadioGroup
              field='title_type'
              label={t('抬头类型')}
              rules={requiredRule(t, '请选择抬头类型')}
              onChange={handleTitleTypeChange}
            >
              <Radio value={TITLE_TYPE_PERSONAL}>{t('个人')}</Radio>
              <Radio value={TITLE_TYPE_COMPANY}>{t('企业')}</Radio>
            </Form.RadioGroup>

            <Form.RadioGroup
              field='invoice_type'
              label={t('发票类型')}
              rules={requiredRule(t, '请选择发票类型')}
              onChange={handleInvoiceTypeChange}
            >
              <Radio value={INVOICE_TYPE_NORMAL}>{t('普票')}</Radio>
              <Radio
                value={INVOICE_TYPE_SPECIAL}
                disabled={titleType === TITLE_TYPE_PERSONAL}
              >
                {t('专票')}
              </Radio>
            </Form.RadioGroup>

            <Form.Input
              field='buyer_name'
              label={
                titleType === TITLE_TYPE_PERSONAL
                  ? t('个人姓名')
                  : t('公司名称')
              }
              placeholder={
                titleType === TITLE_TYPE_PERSONAL
                  ? t('请输入个人姓名')
                  : t('请输入公司名称')
              }
              rules={requiredRule(
                t,
                titleType === TITLE_TYPE_PERSONAL
                  ? '请输入个人姓名'
                  : '请输入公司名称',
              )}
              showClear
            />

            {isCompany && (
              <Form.Input
                field='tax_id'
                label={t('纳税人识别号')}
                placeholder={t('请输入纳税人识别号')}
                rules={requiredRule(t, '请输入纳税人识别号')}
                showClear
              />
            )}

            {isCompany && (
              <>
                <Form.TextArea
                  field='registered_address'
                  label={t('注册地址')}
                  placeholder={t('请输入注册地址')}
                  rules={
                    isCompanySpecial ? requiredRule(t, '请输入注册地址') : []
                  }
                  autosize
                  showClear
                />
                <Form.Input
                  field='registered_phone'
                  label={t('注册电话')}
                  placeholder={t('请输入注册电话')}
                  rules={
                    isCompanySpecial ? requiredRule(t, '请输入注册电话') : []
                  }
                  showClear
                />
                <Form.Input
                  field='bank_name'
                  label={t('开户行')}
                  placeholder={t('请输入开户行')}
                  rules={
                    isCompanySpecial ? requiredRule(t, '请输入开户行') : []
                  }
                  showClear
                />
                <Form.Input
                  field='bank_account'
                  label={t('银行账号')}
                  placeholder={t('请输入银行账号')}
                  rules={
                    isCompanySpecial ? requiredRule(t, '请输入银行账号') : []
                  }
                  showClear
                />
              </>
            )}

            <Form.Input
              field='email'
              label={t('接收邮箱')}
              placeholder={t('请输入接收邮箱')}
              type='email'
              rules={[
                { required: true, message: t('请输入接收邮箱') },
                emailRule(t),
              ]}
              showClear
            />

            <Form.TextArea
              field='remark'
              label={t('备注')}
              placeholder={t('请输入备注')}
              autosize
              showClear
            />
          </Form>
        </Space>
      </Spin>
    </Modal>
  );
};

export default InvoiceRequestModal;
