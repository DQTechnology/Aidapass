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

import React, { useState } from 'react';
import { Button } from '@douyinfe/semi-ui';
import { showError } from '../../../helpers';
import CopyTokensModal from './modals/CopyTokensModal';
import DeleteTokensModal from './modals/DeleteTokensModal';

const TokensActions = ({
  selectedKeys,
  setEditingToken,
  setShowEdit,
  batchCopyTokens,
  batchDeleteTokens,
  credentialModeEnabled,
  t,
}) => {
  const [showCopyModal, setShowCopyModal] = useState(false);
  const [showDeleteModal, setShowDeleteModal] = useState(false);

  const handleCopySelectedTokens = () => {
    if (selectedKeys.length === 0) {
      showError(t('Please select at least one token.'));
      return;
    }
    setShowCopyModal(true);
  };

  const handleDeleteSelectedTokens = () => {
    if (selectedKeys.length === 0) {
      showError(t('Please select at least one token.'));
      return;
    }
    setShowDeleteModal(true);
  };

  const handleConfirmDelete = () => {
    batchDeleteTokens();
    setShowDeleteModal(false);
  };

  return (
    <>
      <div className='flex flex-wrap gap-2 w-full md:w-auto order-2 md:order-1'>
        <Button
          type='primary'
          className='flex-1 md:flex-initial'
          onClick={() => {
            setEditingToken({
              id: undefined,
            });
            setShowEdit(true);
          }}
          size='small'
        >
          {t('Add token')}
        </Button>

        {!credentialModeEnabled && (
          <Button
            type='tertiary'
            className='flex-1 md:flex-initial'
            onClick={handleCopySelectedTokens}
            size='small'
          >
            {t('Copy selected tokens')}
          </Button>
        )}

        <Button
          type='danger'
          className='w-full md:w-auto'
          onClick={handleDeleteSelectedTokens}
          size='small'
        >
          {t('Delete selected tokens')}
        </Button>
      </div>

      {!credentialModeEnabled && (
        <CopyTokensModal
          visible={showCopyModal}
          onCancel={() => setShowCopyModal(false)}
          batchCopyTokens={batchCopyTokens}
          t={t}
        />
      )}

      <DeleteTokensModal
        visible={showDeleteModal}
        onCancel={() => setShowDeleteModal(false)}
        onConfirm={handleConfirmDelete}
        selectedKeys={selectedKeys}
        t={t}
      />
    </>
  );
};

export default TokensActions;
