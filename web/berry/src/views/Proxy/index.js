import { useEffect, useState } from 'react';
import {
  Box,
  Button,
  Card,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogContentText,
  DialogTitle,
  IconButton,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Typography
} from '@mui/material';
import { IconEdit, IconPlus, IconRefresh, IconTrash } from '@tabler/icons-react';
import { API } from 'utils/api';
import { showError, showSuccess } from 'utils/common';

const emptyForm = { name: '', url: '' };

export default function ProxyPage() {
  const [proxies, setProxies] = useState([]);
  const [loading, setLoading] = useState(false);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingProxy, setEditingProxy] = useState(null);
  const [form, setForm] = useState(emptyForm);
  const [saving, setSaving] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState(null);

  const loadProxies = async () => {
    setLoading(true);
    try {
      const res = await API.get('/api/proxy/');
      if (res.data.success) {
        setProxies(res.data.data || []);
      } else {
        showError(res.data.message);
      }
    } catch (error) {
      showError(error.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadProxies();
  }, []);

  const openCreateDialog = () => {
    setEditingProxy(null);
    setForm(emptyForm);
    setDialogOpen(true);
  };

  const openEditDialog = (proxy) => {
    setEditingProxy(proxy);
    setForm({ name: proxy.name, url: proxy.url });
    setDialogOpen(true);
  };

  const saveProxy = async (event) => {
    event.preventDefault();
    if (!form.name.trim() || !form.url.trim()) {
      showError('请填写代理名称和代理地址');
      return;
    }
    setSaving(true);
    try {
      const payload = { name: form.name.trim(), url: form.url.trim() };
      const res = editingProxy
        ? await API.put('/api/proxy/', { ...payload, id: editingProxy.id })
        : await API.post('/api/proxy/', payload);
      if (res.data.success) {
        showSuccess(editingProxy ? '代理更新成功' : '代理创建成功');
        setDialogOpen(false);
        await loadProxies();
      } else {
        showError(res.data.message);
      }
    } catch (error) {
      showError(error.message);
    } finally {
      setSaving(false);
    }
  };

  const deleteProxy = async () => {
    try {
      const res = await API.delete(`/api/proxy/${deleteTarget.id}`);
      if (res.data.success) {
        showSuccess('代理已删除，关联渠道已恢复为不使用代理');
        setDeleteTarget(null);
        await loadProxies();
      } else {
        showError(res.data.message);
      }
    } catch (error) {
      showError(error.message);
    }
  };

  return (
    <Container maxWidth="lg" sx={{ py: 3 }}>
      <Stack direction={{ xs: 'column', sm: 'row' }} justifyContent="space-between" spacing={2} sx={{ mb: 3 }}>
        <Box>
          <Typography variant="h4">代理</Typography>
          <Typography color="text.secondary" sx={{ mt: 0.5 }}>
            配置 HTTP/HTTPS 代理，并在渠道编辑页为渠道单独选择。
          </Typography>
        </Box>
        <Stack direction="row" spacing={1}>
          <Button variant="outlined" startIcon={<IconRefresh size={18} />} disabled={loading} onClick={loadProxies}>
            刷新
          </Button>
          <Button variant="contained" startIcon={<IconPlus size={18} />} onClick={openCreateDialog}>
            添加代理
          </Button>
        </Stack>
      </Stack>

      <Card>
        <TableContainer>
          <Table>
            <TableHead>
              <TableRow>
                <TableCell width={80}>ID</TableCell>
                <TableCell width={200}>名称</TableCell>
                <TableCell>代理地址</TableCell>
                <TableCell width={110} align="right">
                  操作
                </TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {proxies.map((proxy) => (
                <TableRow key={proxy.id} hover>
                  <TableCell>{proxy.id}</TableCell>
                  <TableCell>{proxy.name}</TableCell>
                  <TableCell sx={{ wordBreak: 'break-all' }}>{proxy.url}</TableCell>
                  <TableCell align="right">
                    <IconButton aria-label="编辑代理" onClick={() => openEditDialog(proxy)}>
                      <IconEdit size={18} />
                    </IconButton>
                    <IconButton aria-label="删除代理" color="error" onClick={() => setDeleteTarget(proxy)}>
                      <IconTrash size={18} />
                    </IconButton>
                  </TableCell>
                </TableRow>
              ))}
              {!loading && proxies.length === 0 && (
                <TableRow>
                  <TableCell colSpan={4} align="center" sx={{ py: 6, color: 'text.secondary' }}>
                    尚未配置代理
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </TableContainer>
      </Card>

      <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)} fullWidth maxWidth="sm">
        <form onSubmit={saveProxy}>
          <DialogTitle>{editingProxy ? '编辑代理' : '添加代理'}</DialogTitle>
          <DialogContent>
            <Stack spacing={2.5} sx={{ pt: 1 }}>
              <TextField
                autoFocus
                fullWidth
                label="名称"
                value={form.name}
                onChange={(event) => setForm({ ...form, name: event.target.value })}
                inputProps={{ maxLength: 64 }}
              />
              <TextField
                fullWidth
                label="代理地址"
                placeholder="http://127.0.0.1:7890"
                value={form.url}
                onChange={(event) => setForm({ ...form, url: event.target.value })}
                helperText="支持 http:// 和 https://；如需认证，可填写 http://用户名:密码@主机:端口。"
              />
            </Stack>
          </DialogContent>
          <DialogActions>
            <Button onClick={() => setDialogOpen(false)}>取消</Button>
            <Button type="submit" variant="contained" disabled={saving}>
              保存
            </Button>
          </DialogActions>
        </form>
      </Dialog>

      <Dialog open={Boolean(deleteTarget)} onClose={() => setDeleteTarget(null)}>
        <DialogTitle>删除代理</DialogTitle>
        <DialogContent>
          <DialogContentText>
            确定删除“{deleteTarget?.name}”吗？正在使用该代理的渠道会恢复为“不使用代理”并直接连接上游。
          </DialogContentText>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDeleteTarget(null)}>取消</Button>
          <Button color="error" onClick={deleteProxy}>
            删除
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  );
}
