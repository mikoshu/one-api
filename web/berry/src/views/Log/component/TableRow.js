import PropTypes from 'prop-types';

import { TableRow, TableCell } from '@mui/material';

import { timestamp2string, renderQuota } from 'utils/common';
import Label from 'ui-component/Label';
import LogType from '../type/LogType';

function renderType(type) {
  const typeOption = LogType[type];
  if (typeOption) {
    return (
      <Label variant="filled" color={typeOption.color}>
        {' '}
        {typeOption.text}{' '}
      </Label>
    );
  } else {
    return (
      <Label variant="filled" color="error">
        {' '}
        未知{' '}
      </Label>
    );
  }
}

function renderCacheRate(promptTokens, cachedTokens, type) {
  if (!promptTokens && type !== 2) {
    return '';
  }
  if (!promptTokens || promptTokens <= 0) {
    return (
      <Label color="default" variant="outlined">
        0.0%
      </Label>
    );
  }
  const rate = Math.min(100, ((cachedTokens || 0) / promptTokens) * 100);
  let color = 'default';
  if (rate >= 50) {
    color = 'success';
  } else if (rate > 0) {
    color = 'info';
  }
  return (
    <Label color={color} variant={rate > 0 ? 'soft' : 'outlined'}>
      {rate.toFixed(1)}%
    </Label>
  );
}

export default function LogTableRow({ item, userIsAdmin }) {
  const showTokenInfo = item.type === 2 || item.prompt_tokens > 0 || item.cached_tokens > 0;
  return (
    <>
      <TableRow tabIndex={item.id}>
        <TableCell>{timestamp2string(item.created_at)}</TableCell>

        {userIsAdmin && <TableCell>{item.channel || ''}</TableCell>}
        {userIsAdmin && (
          <TableCell>
            <Label color="default" variant="outlined">
              {item.username}
            </Label>
          </TableCell>
        )}
        <TableCell>
          {item.token_name && (
            <Label color="default" variant="soft">
              {item.token_name}
            </Label>
          )}
        </TableCell>
        <TableCell>{renderType(item.type)}</TableCell>
        <TableCell>
          {item.model_name && (
            <Label color="primary" variant="outlined">
              {item.model_name}
            </Label>
          )}
        </TableCell>
        <TableCell>{item.prompt_tokens || (showTokenInfo ? 0 : '')}</TableCell>
        <TableCell>{showTokenInfo ? item.cached_tokens || 0 : ''}</TableCell>
        <TableCell>{renderCacheRate(item.prompt_tokens, item.cached_tokens, item.type)}</TableCell>
        <TableCell>{item.completion_tokens || (showTokenInfo ? 0 : '')}</TableCell>
        <TableCell>{item.quota ? renderQuota(item.quota, 6) : ''}</TableCell>
        <TableCell>{item.content}</TableCell>
      </TableRow>
    </>
  );
}

LogTableRow.propTypes = {
  item: PropTypes.object,
  userIsAdmin: PropTypes.bool
};
