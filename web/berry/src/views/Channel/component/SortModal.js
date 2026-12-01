import PropTypes from 'prop-types';
import { useEffect, useState } from 'react';
import {
  Box,
  Button,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  IconButton,
  Paper,
  Stack,
  Tooltip,
  Typography
} from '@mui/material';
import {
  IconArrowBarToUp,
  IconArrowDown,
  IconArrowUp,
  IconGripVertical,
  IconRotate
} from '@tabler/icons-react';
import { API } from 'utils/api';
import { showError, showSuccess } from 'utils/common';
import Label from 'ui-component/Label';

const STATUS_MAP = {
  1: { text: '已启用', color: 'success' },
  2: { text: '手动禁用', color: 'error' },
  3: { text: '自动禁用', color: 'warning' }
};

export default function SortModal({ open, onCancel, onSaved }) {
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [draggingId, setDraggingId] = useState(null);
  const [dragOverId, setDragOverId] = useState(null);
  const [dragOverPosition, setDragOverPosition] = useState(null);

  useEffect(() => {
    if (!open) {
      return;
    }
    let cancelled = false;
    const fetchAllChannels = async () => {
      setLoading(true);
      try {
        const res = await API.get('/api/channel/?all=true');
        const { success, message, data } = res.data;
        if (!cancelled) {
          if (success) {
            setItems(data || []);
          } else {
            showError(message);
          }
        }
      } catch (err) {
        if (!cancelled) {
          showError(err?.message || '加载渠道列表失败');
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };
    fetchAllChannels();
    return () => {
      cancelled = true;
    };
  }, [open]);

  const moveItem = (fromIdx, toIdx) => {
    if (fromIdx === toIdx || fromIdx < 0 || toIdx < 0 || toIdx >= items.length) {
      return;
    }
    setItems((prev) => {
      const next = [...prev];
      const [moved] = next.splice(fromIdx, 1);
      next.splice(toIdx, 0, moved);
      return next;
    });
  };

  const handleDragStart = (event, id) => {
    setDraggingId(id);
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('text/plain', String(id));
  };

  const handleDragOver = (event, targetId) => {
    event.preventDefault();
    event.dataTransfer.dropEffect = 'move';
    if (draggingId === null || draggingId === targetId) {
      setDragOverId(null);
      setDragOverPosition(null);
      return;
    }
    const sourceIdx = items.findIndex((c) => c.id === draggingId);
    const targetIdx = items.findIndex((c) => c.id === targetId);
    if (sourceIdx === -1 || targetIdx === -1) {
      return;
    }
    setDragOverId(targetId);
    setDragOverPosition(sourceIdx > targetIdx ? 'top' : 'bottom');
  };

  const handleDrop = (event, targetId) => {
    event.preventDefault();
    if (draggingId !== null && draggingId !== targetId) {
      const sourceIdx = items.findIndex((c) => c.id === draggingId);
      const targetIdx = items.findIndex((c) => c.id === targetId);
      if (sourceIdx !== -1 && targetIdx !== -1) {
        moveItem(sourceIdx, targetIdx);
      }
    }
    setDraggingId(null);
    setDragOverId(null);
    setDragOverPosition(null);
  };

  const handleDragEnd = () => {
    setDraggingId(null);
    setDragOverId(null);
    setDragOverPosition(null);
  };

  const handleSave = async () => {
    setSaving(true);
    try {
      const res = await API.put('/api/channel/order', {
        action: 'reorder',
        ordered_ids: items.map((item) => item.id)
      });
      const { success, message } = res.data;
      if (success) {
        showSuccess('渠道排序已保存！');
        onSaved();
      } else {
        showError(message);
      }
    } catch (err) {
      showError(err?.message || '保存排序失败');
    } finally {
      setSaving(false);
    }
  };

  const handleReset = async () => {
    setSaving(true);
    try {
      const res = await API.put('/api/channel/order', { action: 'reset' });
      const { success, message } = res.data;
      if (success) {
        showSuccess('已恢复默认排序！');
        onSaved();
      } else {
        showError(message);
      }
    } catch (err) {
      showError(err?.message || '恢复默认排序失败');
    } finally {
      setSaving(false);
    }
  };

  return (
    <Dialog open={open} onClose={saving ? undefined : onCancel} fullWidth maxWidth="md">
      <DialogTitle>
        <Typography variant="h4" component="div">
          自定义渠道排序
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
          拖拽渠道卡片或使用右侧按钮调整顺序，排在前面的渠道将优先展示在首页，无需翻页查找。
        </Typography>
      </DialogTitle>
      <DialogContent dividers sx={{ maxHeight: '62vh', p: 2 }}>
        {loading ? (
          <Box sx={{ display: 'flex', justifyContent: 'center', py: 6 }}>
            <CircularProgress />
          </Box>
        ) : items.length === 0 ? (
          <Typography color="text.secondary" align="center" sx={{ py: 4 }}>
            暂无渠道数据
          </Typography>
        ) : (
          <Stack spacing={1}>
            {items.map((item, idx) => {
              const statusInfo = STATUS_MAP[item.status] || { text: '未知', color: 'default' };
              const isDragging = draggingId === item.id;
              const isOverTop = dragOverId === item.id && dragOverPosition === 'top';
              const isOverBottom = dragOverId === item.id && dragOverPosition === 'bottom';
              return (
                <Paper
                  key={item.id}
                  variant="outlined"
                  draggable
                  onDragStart={(e) => handleDragStart(e, item.id)}
                  onDragOver={(e) => handleDragOver(e, item.id)}
                  onDrop={(e) => handleDrop(e, item.id)}
                  onDragEnd={handleDragEnd}
                  sx={{
                    px: 1.5,
                    py: 1,
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    cursor: 'grab',
                    userSelect: 'none',
                    opacity: isDragging ? 0.45 : 1,
                    bgcolor: dragOverId === item.id ? 'action.hover' : 'background.paper',
                    borderTop: isOverTop ? '2px solid #2196f3' : undefined,
                    borderBottom: isOverBottom ? '2px solid #2196f3' : undefined,
                    transition: 'background-color 0.15s ease'
                  }}
                >
                  <Stack direction="row" alignItems="center" spacing={1.5} sx={{ minWidth: 0, flex: 1 }}>
                    <IconGripVertical size={18} style={{ color: '#9e9e9e', flexShrink: 0 }} />
                    <Chip
                      label={`#${idx + 1}`}
                      size="small"
                      color={idx < 10 ? 'primary' : 'default'}
                      variant={idx < 10 ? 'filled' : 'outlined'}
                      sx={{ minWidth: 44, fontWeight: 600 }}
                    />
                    <Typography variant="subtitle1" noWrap sx={{ fontWeight: 500 }}>
                      {item.name}
                    </Typography>
                    <Typography variant="caption" color="text.secondary" sx={{ flexShrink: 0 }}>
                      ID: {item.id}
                    </Typography>
                    {item.group && (
                      <Chip label={item.group} size="small" variant="outlined" sx={{ flexShrink: 0 }} />
                    )}
                    <Box sx={{ flexShrink: 0 }}>
                      <Label color={statusInfo.color} variant="outlined">
                        {statusInfo.text}
                      </Label>
                    </Box>
                  </Stack>

                  <Stack direction="row" alignItems="center" spacing={0.5} sx={{ flexShrink: 0, ml: 1 }}>
                    <Tooltip title="置顶">
                      <span>
                        <IconButton size="small" disabled={idx === 0} onClick={() => moveItem(idx, 0)}>
                          <IconArrowBarToUp size={18} />
                        </IconButton>
                      </span>
                    </Tooltip>
                    <Tooltip title="上移">
                      <span>
                        <IconButton size="small" disabled={idx === 0} onClick={() => moveItem(idx, idx - 1)}>
                          <IconArrowUp size={18} />
                        </IconButton>
                      </span>
                    </Tooltip>
                    <Tooltip title="下移">
                      <span>
                        <IconButton size="small" disabled={idx === items.length - 1} onClick={() => moveItem(idx, idx + 1)}>
                          <IconArrowDown size={18} />
                        </IconButton>
                      </span>
                    </Tooltip>
                  </Stack>
                </Paper>
              );
            })}
          </Stack>
        )}
      </DialogContent>
      <DialogActions sx={{ justifyContent: 'space-between', px: 3, py: 2 }}>
        <Button
          color="warning"
          startIcon={<IconRotate size={16} />}
          onClick={handleReset}
          disabled={saving || loading}
        >
          恢复默认排序
        </Button>
        <Stack direction="row" spacing={1}>
          <Button onClick={onCancel} disabled={saving}>
            取消
          </Button>
          <Button variant="contained" onClick={handleSave} disabled={saving || loading || items.length === 0}>
            {saving && <CircularProgress size={16} sx={{ mr: 1 }} />}
            保存排序
          </Button>
        </Stack>
      </DialogActions>
    </Dialog>
  );
}

SortModal.propTypes = {
  open: PropTypes.bool,
  onCancel: PropTypes.func,
  onSaved: PropTypes.func
};
