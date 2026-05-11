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
import { Empty } from '@douyinfe/semi-ui';
import {
  IllustrationConstruction,
  IllustrationConstructionDark,
} from '@douyinfe/semi-illustrations';
import { useTranslation } from 'react-i18next';
import { API, getCustomPageContentRender, showError } from '../../helpers';

const CACHE_KEY = 'agent_square_content';

const AgentSquare = () => {
  const { t } = useTranslation();
  const [renderContent, setRenderContent] = useState({
    type: 'empty',
    content: '',
  });
  const [loaded, setLoaded] = useState(false);

  const displayAgentSquareContent = async () => {
    const cachedContent = localStorage.getItem(CACHE_KEY) || '';
    setRenderContent(getCustomPageContentRender(cachedContent));

    const res = await API.get('/api/agent_square_content');
    const { success, message, data } = res.data;
    if (success) {
      const rawContent = data || '';
      setRenderContent(getCustomPageContentRender(rawContent));
      localStorage.setItem(CACHE_KEY, rawContent);
    } else {
      showError(message);
      setRenderContent({
        type: 'html',
        content: t('加载智能体广场内容失败...'),
      });
    }

    setLoaded(true);
  };

  useEffect(() => {
    displayAgentSquareContent().then();
  }, []);

  if (loaded && renderContent.type === 'empty') {
    return (
      <div className='mt-[60px] flex justify-center items-center h-screen p-8'>
        <Empty
          image={
            <IllustrationConstruction style={{ width: 150, height: 150 }} />
          }
          darkModeImage={
            <IllustrationConstructionDark style={{ width: 150, height: 150 }} />
          }
          description={t('管理员暂未设置任何智能体广场内容')}
          style={{ padding: '24px' }}
        />
      </div>
    );
  }

  return (
    <div className='overflow-x-hidden w-full'>
      {renderContent.type === 'iframe' ? (
        <iframe
          src={renderContent.content}
          className='w-full h-screen border-none'
        />
      ) : (
        <div
          className='mt-[60px]'
          dangerouslySetInnerHTML={{ __html: renderContent.content }}
        />
      )}
    </div>
  );
};

export default AgentSquare;
