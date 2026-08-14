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

import React from 'react';
import {
  Button,
  Dropdown,
  Space,
  SplitButtonGroup,
  Tag,
  AvatarGroup,
  Avatar,
  Tooltip,
  Progress,
  Popover,
  Typography,
  Input,
  Modal,
} from '@douyinfe/semi-ui';
import {
  timestamp2string,
  renderGroup,
  renderQuota,
  getModelCategories,
  showError,
} from '../../../helpers';
import {
  IconTreeTriangleDown,
  IconCopy,
  IconEyeOpened,
  IconEyeClosed,
} from '@douyinfe/semi-icons';
import { isCredentialToken } from '../../../helpers/tokenCredential';

const getProgressColor = (pct) => {
  if (pct === 100) return 'var(--semi-color-success)';
  if (pct <= 10) return 'var(--semi-color-danger)';
  if (pct <= 30) return 'var(--semi-color-warning)';
  return undefined;
};

function renderTimestamp(timestamp) {
  return <>{timestamp2string(timestamp)}</>;
}

const renderStatus = (text, record, t) => {
  const enabled = text === 1;

  let tagColor = 'black';
  let tagText = t('Unknown');
  if (enabled) {
    tagColor = 'green';
    tagText = t('Enabled');
  } else if (text === 2) {
    tagColor = 'red';
    tagText = t('Disabled');
  } else if (text === 3) {
    tagColor = 'yellow';
    tagText = t('Expired');
  } else if (text === 4) {
    tagColor = 'grey';
    tagText = t('Exhausted');
  }

  return (
    <Tag color={tagColor} shape='circle' size='small'>
      {tagText}
    </Tag>
  );
};

const renderGroupColumn = (text, record, t, groupRatios = {}) => {
  if (text === 'auto') {
    return (
      <Tooltip
        content={t(
          'Current group is auto. The system will pick the best available group and fall back when needed.',
        )}
        position='top'
      >
        <Tag color='white' shape='circle'>
          {t('Smart routing')}
          {record && record.cross_group_retry ? ` (${t('cross-group')})` : ''}
        </Tag>
      </Tooltip>
    );
  }
  const ratio = groupRatios[text];
  return (
    <span className='flex items-center gap-1'>
      {renderGroup(text)}
      {ratio !== undefined && (
        <Tag size='small' color='green' shape='circle'>
          {ratio}x
        </Tag>
      )}
    </span>
  );
};

const renderCredentialUsername = (text, record, t) => {
  if (!isCredentialToken(record) || !text) {
    return (
      <Tag color='white' shape='circle'>
        {t('None')}
      </Tag>
    );
  }
  return <Typography.Text copyable={{ content: text }}>{text}</Typography.Text>;
};

const renderTokenKey = (
  text,
  record,
  showKeys,
  resolvedTokenKeys,
  loadingTokenKeys,
  toggleTokenVisibility,
  copyTokenKey,
  copyTokenConnectionString,
  t,
) => {
  if (isCredentialToken(record)) {
    return (
      <Tag color='white' shape='circle'>
        {t('Basic Auth')}
      </Tag>
    );
  }

  const revealed = !!showKeys[record.id];
  const loading = !!loadingTokenKeys[record.id];
  const keyValue =
    revealed && resolvedTokenKeys[record.id]
      ? resolvedTokenKeys[record.id]
      : record.key || '';
  const displayedKey = keyValue ? `sk-${keyValue}` : '';

  return (
    <div className='w-[200px]'>
      <Input
        readOnly
        value={displayedKey}
        size='small'
        suffix={
          <div className='flex items-center'>
            <Button
              theme='borderless'
              size='small'
              type='tertiary'
              icon={revealed ? <IconEyeClosed /> : <IconEyeOpened />}
              loading={loading}
              aria-label='toggle token visibility'
              onClick={async (e) => {
                e.stopPropagation();
                await toggleTokenVisibility(record);
              }}
            />
            <Dropdown
              trigger='click'
              position='bottomRight'
              clickToHide
              menu={[
                {
                  node: 'item',
                  name: t('Copy key'),
                  onClick: () => copyTokenKey(record),
                },
                {
                  node: 'item',
                  name: t('Copy connection info'),
                  onClick: () => copyTokenConnectionString(record),
                },
              ]}
            >
              <Button
                theme='borderless'
                size='small'
                type='tertiary'
                icon={<IconCopy />}
                loading={loading}
                aria-label='copy token key'
                onClick={async (e) => {
                  e.stopPropagation();
                }}
              />
            </Dropdown>
          </div>
        }
      />
    </div>
  );
};

const renderTokenPassword = (
  text,
  record,
  showPasswords,
  resolvedTokenPasswords,
  loadingTokenPasswords,
  toggleTokenPasswordVisibility,
  copyTokenPassword,
  copyTokenBasicAuth,
  t,
) => {
  if (!isCredentialToken(record)) {
    return (
      <Tag color='white' shape='circle'>
        {t('None')}
      </Tag>
    );
  }

  const revealed = !!showPasswords[record.id];
  const loading = !!loadingTokenPasswords[record.id];
  const passwordValue =
    revealed && resolvedTokenPasswords[record.id]
      ? resolvedTokenPasswords[record.id]
      : '';

  return (
    <div className='w-[220px]'>
      <Input
        readOnly
        value={passwordValue}
        size='small'
        suffix={
          <div className='flex items-center'>
            <Button
              theme='borderless'
              size='small'
              type='tertiary'
              icon={revealed ? <IconEyeClosed /> : <IconEyeOpened />}
              loading={loading}
              aria-label='toggle token password visibility'
              onClick={async (e) => {
                e.stopPropagation();
                await toggleTokenPasswordVisibility(record);
              }}
            />
            <Dropdown
              trigger='click'
              position='bottomRight'
              clickToHide
              menu={[
                {
                  node: 'item',
                  name: t('Copy password'),
                  onClick: () => copyTokenPassword(record),
                },
                {
                  node: 'item',
                  name: t('Copy Basic Auth header'),
                  onClick: () => copyTokenBasicAuth(record),
                },
              ]}
            >
              <Button
                theme='borderless'
                size='small'
                type='tertiary'
                icon={<IconCopy />}
                loading={loading}
                aria-label='copy token password or credential'
                onClick={async (e) => {
                  e.stopPropagation();
                }}
              />
            </Dropdown>
          </div>
        }
      />
    </div>
  );
};

const renderModelLimits = (text, record, t) => {
  if (record.model_limits_enabled && text) {
    const models = text.split(',').filter(Boolean);
    const categories = getModelCategories(t);

    const vendorAvatars = [];
    const matchedModels = new Set();
    Object.entries(categories).forEach(([key, category]) => {
      if (key === 'all') return;
      if (!category.icon || !category.filter) return;
      const vendorModels = models.filter((m) =>
        category.filter({ model_name: m }),
      );
      if (vendorModels.length > 0) {
        vendorAvatars.push(
          <Tooltip
            key={key}
            content={vendorModels.join(', ')}
            position='top'
            showArrow
          >
            <Avatar
              size='extra-extra-small'
              alt={category.label}
              color='transparent'
            >
              {category.icon}
            </Avatar>
          </Tooltip>,
        );
        vendorModels.forEach((m) => matchedModels.add(m));
      }
    });

    const unmatchedModels = models.filter((m) => !matchedModels.has(m));
    if (unmatchedModels.length > 0) {
      vendorAvatars.push(
        <Tooltip
          key='unknown'
          content={unmatchedModels.join(', ')}
          position='top'
          showArrow
        >
          <Avatar size='extra-extra-small' alt='unknown'>
            {t('Other')}
          </Avatar>
        </Tooltip>,
      );
    }

    return <AvatarGroup size='extra-extra-small'>{vendorAvatars}</AvatarGroup>;
  }
  return (
    <Tag color='white' shape='circle'>
      {t('Unlimited')}
    </Tag>
  );
};

const renderAllowIps = (text, t) => {
  if (!text || text.trim() === '') {
    return (
      <Tag color='white' shape='circle'>
        {t('Unlimited')}
      </Tag>
    );
  }

  const ips = text
    .split('\n')
    .map((ip) => ip.trim())
    .filter(Boolean);

  const displayIps = ips.slice(0, 1);
  const extraCount = ips.length - displayIps.length;

  const ipTags = displayIps.map((ip, idx) => (
    <Tag key={idx} shape='circle'>
      {ip}
    </Tag>
  ));

  if (extraCount > 0) {
    ipTags.push(
      <Tooltip
        key='extra'
        content={ips.slice(1).join(', ')}
        position='top'
        showArrow
      >
        <Tag shape='circle'>{'+' + extraCount}</Tag>
      </Tooltip>,
    );
  }

  return <Space wrap>{ipTags}</Space>;
};

const renderQuotaUsage = (text, record, t) => {
  const { Paragraph } = Typography;
  const used = parseInt(record.used_quota) || 0;
  const remain = parseInt(record.remain_quota) || 0;
  const total = used + remain;
  if (record.unlimited_quota) {
    const popoverContent = (
      <div className='text-xs p-2'>
        <Paragraph copyable={{ content: renderQuota(used) }}>
          {t('Used quota')}: {renderQuota(used)}
        </Paragraph>
      </div>
    );
    return (
      <Popover content={popoverContent} position='top'>
        <Tag color='white' shape='circle'>
          {t('Unlimited quota')}
        </Tag>
      </Popover>
    );
  }
  const percent = total > 0 ? (remain / total) * 100 : 0;
  const popoverContent = (
    <div className='text-xs p-2'>
      <Paragraph copyable={{ content: renderQuota(used) }}>
        {t('Used quota')}: {renderQuota(used)}
      </Paragraph>
      <Paragraph copyable={{ content: renderQuota(remain) }}>
        {t('Remaining quota')}: {renderQuota(remain)} ({percent.toFixed(0)}%)
      </Paragraph>
      <Paragraph copyable={{ content: renderQuota(total) }}>
        {t('Total quota')}: {renderQuota(total)}
      </Paragraph>
    </div>
  );
  return (
    <Popover content={popoverContent} position='top'>
      <Tag color='white' shape='circle'>
        <div className='flex flex-col items-end'>
          <span className='text-xs leading-none'>{`${renderQuota(remain)} / ${renderQuota(total)}`}</span>
          <Progress
            percent={percent}
            stroke={getProgressColor(percent)}
            aria-label='quota usage'
            format={() => `${percent.toFixed(0)}%`}
            style={{ width: '100%', marginTop: '1px', marginBottom: 0 }}
          />
        </div>
      </Tag>
    </Popover>
  );
};

const renderOperations = (
  text,
  record,
  onOpenLink,
  setEditingToken,
  setShowEdit,
  manageToken,
  refresh,
  credentialModeEnabled,
  t,
) => {
  const credentialToken = isCredentialToken(record);
  let chatsArray = [];
  try {
    const raw = localStorage.getItem('chats');
    const parsed = JSON.parse(raw);
    if (Array.isArray(parsed)) {
      for (let i = 0; i < parsed.length; i++) {
        const item = parsed[i];
        const name = Object.keys(item)[0];
        if (!name) continue;
        chatsArray.push({
          node: 'item',
          key: i,
          name,
          value: item[name],
          onClick: () => onOpenLink(name, item[name], record),
        });
      }
    }
  } catch (_) {
    showError(
      t(
        'Chat link configuration is invalid. Please contact the administrator.',
      ),
    );
  }

  return (
    <Space wrap>
      {!credentialToken && (
        <SplitButtonGroup
          className='overflow-hidden'
          aria-label={t('Token action group')}
        >
          <Button
            size='small'
            type='tertiary'
            onClick={() => {
              if (chatsArray.length === 0) {
                showError(
                  t('Please ask the administrator to configure chat links.'),
                );
              } else {
                const first = chatsArray[0];
                onOpenLink(first.name, first.value, record);
              }
            }}
          >
            {t('Chat')}
          </Button>
          <Dropdown trigger='click' position='bottomRight' menu={chatsArray}>
            <Button
              type='tertiary'
              icon={<IconTreeTriangleDown />}
              size='small'
            ></Button>
          </Dropdown>
        </SplitButtonGroup>
      )}

      {record.status === 1 ? (
        <Button
          type='danger'
          size='small'
          onClick={async () => {
            await manageToken(record.id, 'disable', record);
            await refresh();
          }}
        >
          {t('Disable')}
        </Button>
      ) : (
        <Button
          size='small'
          onClick={async () => {
            await manageToken(record.id, 'enable', record);
            await refresh();
          }}
        >
          {t('Enable')}
        </Button>
      )}

      <Button
        type='tertiary'
        size='small'
        onClick={() => {
          setEditingToken(record);
          setShowEdit(true);
        }}
      >
        {t('Edit')}
      </Button>

      <Button
        type='danger'
        size='small'
        onClick={() => {
          Modal.confirm({
            title: t('Delete this token?'),
            content: t('This action cannot be undone.'),
            onOk: () => {
              (async () => {
                await manageToken(record.id, 'delete', record);
                await refresh();
              })();
            },
          });
        }}
      >
        {t('Delete')}
      </Button>
    </Space>
  );
};

export const getTokensColumns = ({
  t,
  showKeys,
  resolvedTokenKeys,
  loadingTokenKeys,
  showPasswords,
  resolvedTokenPasswords,
  loadingTokenPasswords,
  toggleTokenVisibility,
  toggleTokenPasswordVisibility,
  copyTokenKey,
  copyTokenPassword,
  copyTokenBasicAuth,
  copyTokenConnectionString,
  manageToken,
  onOpenLink,
  setEditingToken,
  setShowEdit,
  refresh,
  groupRatios = {},
  showCredentialUsernameColumn = false,
  showCredentialPasswordColumn = false,
  credentialModeEnabled = false,
}) => {
  const columns = [
    {
      title: t('Name'),
      dataIndex: 'name',
    },
  ];

  if (showCredentialUsernameColumn) {
    columns.push({
      title: t('Username'),
      dataIndex: 'username',
      key: 'credential_username',
      render: (text, record) => renderCredentialUsername(text, record, t),
    });
  }

  if (showCredentialPasswordColumn) {
    columns.push({
      title: t('Password'),
      dataIndex: 'password',
      key: 'credential_password',
      render: (text, record) =>
        renderTokenPassword(
          text,
          record,
          showPasswords,
          resolvedTokenPasswords,
          loadingTokenPasswords,
          toggleTokenPasswordVisibility,
          copyTokenPassword,
          copyTokenBasicAuth,
          t,
        ),
    });
  }

  columns.push(
    {
      title: t('Status'),
      dataIndex: 'status',
      key: 'status',
      render: (text, record) => renderStatus(text, record, t),
    },
    {
      title: t('Remaining / total'),
      key: 'quota_usage',
      render: (text, record) => renderQuotaUsage(text, record, t),
    },
    {
      title: t('Group'),
      dataIndex: 'group',
      key: 'group',
      render: (text, record) => renderGroupColumn(text, record, t, groupRatios),
    },
  );

  columns.push({
    title: t('Key'),
    key: 'token_key',
    render: (text, record) =>
      renderTokenKey(
        text,
        record,
        showKeys,
        resolvedTokenKeys,
        loadingTokenKeys,
        toggleTokenVisibility,
        copyTokenKey,
        copyTokenConnectionString,
        t,
      ),
  });

  columns.push(
    {
      title: t('Models'),
      dataIndex: 'model_limits',
      render: (text, record) => renderModelLimits(text, record, t),
    },
    {
      title: t('IP restriction'),
      dataIndex: 'allow_ips',
      render: (text) => renderAllowIps(text, t),
    },
    {
      title: t('Created at'),
      dataIndex: 'created_time',
      render: (text) => {
        return <div>{renderTimestamp(text)}</div>;
      },
    },
    {
      title: t('最后使用时间'),
      dataIndex: 'accessed_time',
      render: (text, record, index) => {
        return <div>{text ? renderTimestamp(text) : '-'}</div>;
      },
    },
    {
      title: t('过期时间'),
      dataIndex: 'expired_time',
      render: (text, record) => {
        return (
          <div>
            {record.expired_time === -1
              ? t('Never expires')
              : renderTimestamp(text)}
          </div>
        );
      },
    },
    {
      title: '',
      dataIndex: 'operate',
      fixed: 'right',
      render: (text, record) =>
        renderOperations(
          text,
          record,
          onOpenLink,
          setEditingToken,
          setShowEdit,
          manageToken,
          refresh,
          credentialModeEnabled,
          t,
        ),
    },
  );

  return columns;
};
