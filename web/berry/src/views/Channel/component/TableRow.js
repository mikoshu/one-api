import PropTypes from "prop-types";
import { useEffect, useRef, useState } from "react";

import { showInfo, showError, renderNumber } from "utils/common";
import { API } from "utils/api";
import { CHANNEL_OPTIONS } from "constants/ChannelConstants";

import {
  Popover,
  TableRow,
  MenuItem,
  TableCell,
  IconButton,
  TextField,
  Dialog,
  DialogActions,
  DialogContent,
  DialogContentText,
  DialogTitle,
  Tooltip,
  Button,
  FormControl,
  InputLabel,
  Select,
  Typography,
  Box,
  CircularProgress,
} from "@mui/material";

import Label from "ui-component/Label";
import TableSwitch from "ui-component/Switch";

import ResponseTimeLabel from "./ResponseTimeLabel";
import GroupLabel from "./GroupLabel";
import NameLabel from "./NameLabel";

import { IconArrowBarToUp, IconDotsVertical, IconEdit, IconGripVertical, IconTrash } from "@tabler/icons-react";

export default function ChannelTableRow({
  item,
  manageChannel,
  handleOpenModal,
  setModalChannelId,
  canDrag,
  isDragging,
  dragOverPosition,
  onDragStart,
  onDragOver,
  onDrop,
  onDragEnd,
  onPinTop,
}) {
  const allowDragRef = useRef(false);
  const [open, setOpen] = useState(null);
  const [openDelete, setOpenDelete] = useState(false);
  const [openTest, setOpenTest] = useState(false);
  const [testModel, setTestModel] = useState(item.models.split(',').filter(Boolean)[0] || '');
  const [testMode, setTestMode] = useState('chat');
  const [testPrompt, setTestPrompt] = useState('你好，请简短介绍一下你自己。');
  const [testImage, setTestImage] = useState('');
  const [videoProvider, setVideoProvider] = useState('teleai');
  const [videoSeconds, setVideoSeconds] = useState(5);
  const [videoResolution, setVideoResolution] = useState('720P');
  const [videoRatio, setVideoRatio] = useState('16:9');
  const [videoSize, setVideoSize] = useState('1280x720');
  const [firstFrame, setFirstFrame] = useState('');
  const [lastFrame, setLastFrame] = useState('');
  const [videoURL, setVideoURL] = useState('');
  const [videoPollError, setVideoPollError] = useState('');
  const [testResult, setTestResult] = useState(null);
  const [testing, setTesting] = useState(false);
  const [statusSwitch, setStatusSwitch] = useState(item.status);
  const [priorityValve, setPriority] = useState(item.priority);
  const [responseTimeData, setResponseTimeData] = useState({
    test_time: item.test_time,
    response_time: item.response_time,
  });
  const [itemBalance, setItemBalance] = useState(item.balance);

  useEffect(() => () => {
    if (videoURL.startsWith('blob:')) URL.revokeObjectURL(videoURL);
  }, [videoURL]);

  useEffect(() => {
    const video = testResult?.video;
    if (!openTest || !video?.id || videoPollError) return;
    const abort = new AbortController();
    const completed = ['completed', 'SUCCEEDED'].includes(video.status);
    if (completed) {
      if (video.url && !videoURL) {
        if (video.provider === 'openai') {
          API.get(video.url, { responseType: 'blob', signal: abort.signal }).then((res) => {
            if (abort.signal.aborted) return;
            if (!res || !res.data?.type?.startsWith('video/')) {
              setVideoPollError('视频下载失败，请稍后重试');
              return;
            }
            setVideoURL(URL.createObjectURL(res.data));
          }).catch((error) => {
            if (!abort.signal.aborted) setVideoPollError(error.message || '视频下载失败');
          });
        } else {
          setVideoURL(video.url);
        }
      }
      return () => abort.abort();
    }
    if (['failed', 'FAILED', 'UNKNOWN', 'cancelled', 'CANCELED'].includes(video.status)) return;
    const timer = setTimeout(async () => {
      try {
        const res = await API.get(`/api/channel/test/${item.id}/video/${encodeURIComponent(video.id)}`, { signal: abort.signal });
        if (abort.signal.aborted) return;
        if (!res?.data?.success) {
          setVideoPollError(res?.data?.message || '查询失败，请稍后重试');
          return;
        }
        setTestResult((previous) => ({ ...previous, ...res.data }));
      } catch (error) {
        if (!abort.signal.aborted) setVideoPollError(error.message || '视频任务查询失败');
      }
    }, 5000);
    return () => {
      clearTimeout(timer);
      abort.abort();
    };
  }, [openTest, testResult, item.id, videoURL, videoPollError]);

  const selectVideoProvider = (provider) => {
    setVideoProvider(provider);
    setVideoSeconds(provider === 'teleai' ? 5 : 4);
    const matchingModel = item.models.split(',').find((model) => provider === 'teleai' ? /^Xing-Video/i.test(model) : /^sora-/i.test(model));
    if (matchingModel) setTestModel(matchingModel);
  };

  const handleDeleteOpen = () => {
    handleCloseMenu();
    setOpenDelete(true);
  };

  const handleDeleteClose = () => {
    setOpenDelete(false);
  };

  const handleOpenMenu = (event) => {
    setOpen(event.currentTarget);
  };

  const handleCloseMenu = () => {
    setOpen(null);
  };

  const handleStatus = async () => {
    const switchVlue = statusSwitch === 1 ? 2 : 1;
    const { success } = await manageChannel(item.id, "status", switchVlue);
    if (success) {
      setStatusSwitch(switchVlue);
    }
  };

  const handlePriority = async (event) => {
    const currentValue = parseInt(event.target.value);
    if (isNaN(currentValue) || currentValue === priorityValve) {
      return;
    }

    if (currentValue < 0) {
      showError("优先级不能小于 0");
      return;
    }

    await manageChannel(item.id, "priority", currentValue);
    setPriority(currentValue);
  };

  const handleResponseTime = () => {
    setOpenTest(true);
  };

  const runTest = async () => {
    if (testMode === 'image_edit' && !testImage) {
      showError('请先选择要修改的图片');
      return;
    }
    setTesting(true);
    setTestResult(null);
    setVideoURL('');
    setVideoPollError('');
    try {
      const res = await API.post(`/api/channel/test/${item.id}`, {
        model: testModel,
        mode: testMode,
        prompt: testPrompt,
        image: testImage,
        videoProvider,
        seconds: Number(videoSeconds),
        resolution: videoResolution,
        ratio: videoRatio,
        size: videoSize,
        firstFrame,
        lastFrame: videoProvider === 'teleai' ? lastFrame : '',
      });
      const { success, time, message, response, rawResponse, imageUrls, video } = res.data;
      setTestResult({ success, message, response, rawResponse, imageUrls: imageUrls || [], time, video, request: testPrompt });
      if (success) {
        setResponseTimeData({
          test_time: Date.now() / 1000,
          response_time: time * 1000,
        });
        showInfo(video ? '视频任务已提交，正在查询生成进度。' : `渠道 ${item.name} 测试成功，耗时 ${time.toFixed(2)} 秒。`);
      } else {
        showError(message);
      }
    } catch (error) {
      showError(error);
    } finally {
      setTesting(false);
    }
  };

  const handleTestImage = (event) => {
    const file = event.target.files?.[0];
    if (!file) return;
    const reader = new FileReader();
    reader.onload = () => setTestImage(reader.result);
    reader.readAsDataURL(file);
  };

  const updateChannelBalance = async () => {
    const res = await API.get(`/api/channel/update_balance/${item.id}`);
    const { success, message, balance } = res.data;
    if (success) {
      setItemBalance(balance);

      showInfo(`余额更新成功！`);
    } else {
      showError(message);
    }
  };

  const handleDelete = async () => {
    handleCloseMenu();
    await manageChannel(item.id, "delete", "");
  };

  return (
    <>
      <TableRow
        tabIndex={item.id}
        draggable={canDrag}
        onDragStart={(event) => {
          if (!canDrag || !allowDragRef.current) {
            event.preventDefault();
            return;
          }
          onDragStart?.(event, item.id);
        }}
        onDragOver={(event) => {
          if (!canDrag) return;
          onDragOver?.(event, item.id);
        }}
        onDrop={(event) => {
          if (!canDrag) return;
          onDrop?.(event, item.id);
        }}
        onDragEnd={(event) => {
          allowDragRef.current = false;
          onDragEnd?.(event);
        }}
        sx={{
          opacity: isDragging ? 0.45 : 1,
          backgroundColor: dragOverPosition ? "action.hover" : undefined,
          "& td": {
            borderTop: dragOverPosition === "top" ? "2px solid #2196f3" : undefined,
            borderBottom: dragOverPosition === "bottom" ? "2px solid #2196f3" : undefined,
          },
        }}
      >
        <TableCell
          sx={{
            width: 42,
            px: 1,
            cursor: canDrag ? "grab" : "not-allowed",
            color: canDrag ? "text.secondary" : "text.disabled",
          }}
          onMouseDown={() => {
            if (canDrag) {
              allowDragRef.current = true;
            }
          }}
          onMouseUp={() => {
            allowDragRef.current = false;
          }}
        >
          <Tooltip title={canDrag ? "拖拽调整顺序" : "搜索状态下不支持拖拽排序"} placement="top">
            <Box sx={{ display: "inline-flex", alignItems: "center" }}>
              <IconGripVertical size={18} />
            </Box>
          </Tooltip>
        </TableCell>
        <TableCell>{item.id}</TableCell>

        <TableCell>
          <NameLabel name={item.name} models={item.models} />
        </TableCell>

        <TableCell>
          <GroupLabel group={item.group} />
        </TableCell>

        <TableCell>
          {!CHANNEL_OPTIONS[item.type] ? (
            <Label color="error" variant="outlined">
              未知
            </Label>
          ) : (
            <Label color={CHANNEL_OPTIONS[item.type].color} variant="outlined">
              {CHANNEL_OPTIONS[item.type].text}
            </Label>
          )}
        </TableCell>

        <TableCell>
          <Tooltip
            title={(() => {
              switch (statusSwitch) {
                case 1:
                  return "已启用";
                case 2:
                  return "本渠道被手动禁用";
                case 3:
                  return "本渠道被程序自动禁用";
                default:
                  return "未知";
              }
            })()}
            placement="top"
          >
            <TableSwitch
              id={`switch-${item.id}`}
              checked={statusSwitch === 1}
              onChange={handleStatus}
            />
          </Tooltip>
        </TableCell>

        <TableCell>
          <ResponseTimeLabel
            test_time={responseTimeData.test_time}
            response_time={responseTimeData.response_time}
            handle_action={handleResponseTime}
          />
        </TableCell>
        <TableCell>{renderNumber(item.used_quota)}</TableCell>
        <TableCell>
          <Tooltip
            title={"点击更新余额"}
            placement="top"
            onClick={updateChannelBalance}
          >
            {renderBalance(item.type, itemBalance)}
          </Tooltip>
        </TableCell>
        <TableCell>
          <TextField
            id={`priority-${item.id}`}
            onBlur={handlePriority}
            type="number"
            label="优先级"
            variant="standard"
            defaultValue={item.priority}
            inputProps={{ min: "0" }}
            sx={{ width: 80 }}
          />
        </TableCell>

        <TableCell>
          <IconButton
            onClick={handleOpenMenu}
            sx={{ color: "rgb(99, 115, 129)" }}
          >
            <IconDotsVertical />
          </IconButton>
        </TableCell>
      </TableRow>

      <Popover
        open={!!open}
        anchorEl={open}
        onClose={handleCloseMenu}
        anchorOrigin={{ vertical: "top", horizontal: "left" }}
        transformOrigin={{ vertical: "top", horizontal: "right" }}
        PaperProps={{
          sx: { width: 140 },
        }}
      >
        <MenuItem
          onClick={() => {
            handleCloseMenu();
            onPinTop?.(item.id);
          }}
        >
          <IconArrowBarToUp style={{ marginRight: "16px" }} />
          置顶
        </MenuItem>
        <MenuItem
          onClick={() => {
            handleCloseMenu();
            handleOpenModal();
            setModalChannelId(item.id);
          }}
        >
          <IconEdit style={{ marginRight: "16px" }} />
          编辑
        </MenuItem>
        <MenuItem onClick={handleDeleteOpen} sx={{ color: "error.main" }}>
          <IconTrash style={{ marginRight: "16px" }} />
          删除
        </MenuItem>
      </Popover>

      <Dialog open={openTest} onClose={() => setOpenTest(false)} fullWidth maxWidth="sm">
        <DialogTitle>选择测试模型</DialogTitle>
        <DialogContent dividers>
          <FormControl fullWidth margin="dense">
            <InputLabel id={`test-model-label-${item.id}`}>模型</InputLabel>
            <Select labelId={`test-model-label-${item.id}`} value={testModel} label="模型" onChange={(event) => setTestModel(event.target.value)}>
              {item.models.split(',').filter(Boolean).map((model) => <MenuItem key={model} value={model}>{model}</MenuItem>)}
            </Select>
          </FormControl>
          <FormControl fullWidth margin="dense">
            <InputLabel id={`test-mode-label-${item.id}`}>测试类型</InputLabel>
            <Select labelId={`test-mode-label-${item.id}`} value={testMode} label="测试类型" onChange={(event) => {
              setTestMode(event.target.value);
              if (event.target.value === 'video_generation') {
                selectVideoProvider(videoProvider);
                setTestPrompt('一只柯基犬在夕阳下的沙滩上奔跑，海浪拍打岸边，镜头跟随小狗。');
              }
            }}>
              <MenuItem value="chat">文字对话</MenuItem>
              <MenuItem value="image_generation">生图</MenuItem>
              <MenuItem value="image_edit">改图</MenuItem>
              <MenuItem value="video_generation">视频生成</MenuItem>
            </Select>
          </FormControl>
          {testMode === 'video_generation' && (
            <>
              <TextField select fullWidth margin="dense" label="视频接口" value={videoProvider} onChange={(event) => selectVideoProvider(event.target.value)}>
                <MenuItem value="teleai">TeleAI 星辰视频</MenuItem>
                <MenuItem value="openai">OpenAI 视频（Sora 兼容）</MenuItem>
              </TextField>
              <Typography variant="body2" color="text.secondary" sx={{ my: 1 }}>
                {videoProvider === 'teleai' ? '使用 Xing-Video2.1 或映射到该模型的名称，支持文生视频及首尾帧生视频。' : '使用 sora-2、sora-2-pro 或上游支持的兼容模型。'}
                测试会实际调用上游生成视频，上游可能收费。关闭窗口暂停查询，重新打开可继续。
              </Typography>
              {videoProvider === 'teleai' ? (
                <>
                  <TextField fullWidth margin="dense" type="number" label="视频时长（秒）" value={videoSeconds} onChange={(event) => setVideoSeconds(event.target.value)} inputProps={{ min: 5, max: 15, step: 0.1 }} />
                  <TextField select fullWidth margin="dense" label="分辨率" value={videoResolution} onChange={(event) => setVideoResolution(event.target.value)}>
                    {['720P', '480P'].map((value) => <MenuItem key={value} value={value}>{value}</MenuItem>)}
                  </TextField>
                  <TextField select fullWidth margin="dense" label="画面比例（仅文生视频）" value={videoRatio} onChange={(event) => setVideoRatio(event.target.value)}>
                    {['16:9', '4:3', '1:1', '3:4', '9:16', '21:9'].map((value) => <MenuItem key={value} value={value}>{value}</MenuItem>)}
                  </TextField>
                </>
              ) : (
                <>
                  <TextField select fullWidth margin="dense" label="视频时长（秒）" value={videoSeconds} onChange={(event) => setVideoSeconds(event.target.value)}>
                    {[4, 8, 12].map((value) => <MenuItem key={value} value={value}>{value}</MenuItem>)}
                  </TextField>
                  <TextField select fullWidth margin="dense" label="视频尺寸" value={videoSize} onChange={(event) => setVideoSize(event.target.value)}>
                    {['1280x720', '720x1280', '1792x1024', '1024x1792'].map((value) => <MenuItem key={value} value={value}>{value}</MenuItem>)}
                  </TextField>
                </>
              )}
              <TextField fullWidth margin="dense" label="首帧图片 URL（可选）" value={firstFrame} onChange={(event) => setFirstFrame(event.target.value)} />
              {videoProvider === 'teleai' && <TextField fullWidth margin="dense" label="尾帧图片 URL（可选）" value={lastFrame} onChange={(event) => setLastFrame(event.target.value)} />}
            </>
          )}
          <TextField
            fullWidth
            multiline
            minRows={3}
            margin="dense"
            label="测试内容"
            value={testPrompt}
            onChange={(event) => setTestPrompt(event.target.value)}
          />
          {testMode === 'image_edit' && (
            <TextField fullWidth type="file" margin="dense" onChange={handleTestImage} inputProps={{ accept: 'image/*' }} InputLabelProps={{ shrink: true }} label="待修改图片" />
          )}
          {testResult && (
            <Box sx={{ mt: 2 }}>
              <Typography variant="subtitle1">发送内容</Typography>
              <Box component="pre" sx={{ whiteSpace: 'pre-wrap', wordBreak: 'break-word', p: 1, bgcolor: 'grey.100', borderRadius: 1 }}>{testResult.request}</Box>
              <Typography variant="subtitle1">返回结果</Typography>
              {testResult.video && (
                <Box sx={{ my: 1 }}>
                  <Typography variant="body2">任务：{testResult.video.id}</Typography>
                  <Typography variant="body2">状态：{({ PENDING: '排队中', RUNNING: '生成中', SUCCEEDED: '已完成', FAILED: '失败', UNKNOWN: '任务不存在或状态未知', queued: '排队中', in_progress: '生成中', completed: '已完成', failed: '失败' })[testResult.video.status] || testResult.video.status}{typeof testResult.video.progress === 'number' ? `（${testResult.video.progress}%）` : ''}</Typography>
                  {videoPollError && <Typography color="error" variant="body2">{videoPollError}</Typography>}
                  {videoPollError && <Button onClick={() => setVideoPollError('')}>重试查询 / 下载</Button>}
                  {videoURL && <>
                    <Box component="video" controls src={videoURL} sx={{ width: '100%', maxHeight: 360, mt: 1 }} />
                    <Button component="a" href={videoURL} target="_blank" rel="noopener noreferrer" download="video-test.mp4">打开 / 下载视频</Button>
                  </>}
                </Box>
              )}
              {testResult.imageUrls.length > 0 ? testResult.imageUrls.map((src) => <Box key={src} component="img" src={src} alt="测试结果" sx={{ maxWidth: '100%', maxHeight: 360, display: 'block', mb: 1 }} />) : <Box component="pre" sx={{ whiteSpace: 'pre-wrap', wordBreak: 'break-word', p: 1, bgcolor: 'grey.100', borderRadius: 1 }}>{testResult.response || testResult.rawResponse || testResult.message}</Box>}
            </Box>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setOpenTest(false)}>取消</Button>
          <Button variant="contained" onClick={runTest} disabled={!testModel || testing}>{testing && <CircularProgress size={16} sx={{ mr: 1 }} />}测试</Button>
        </DialogActions>
      </Dialog>

      <Dialog open={openDelete} onClose={handleDeleteClose}>
        <DialogTitle>删除渠道</DialogTitle>
        <DialogContent>
          <DialogContentText>是否删除渠道 {item.name}？</DialogContentText>
        </DialogContent>
        <DialogActions>
          <Button onClick={handleDeleteClose}>关闭</Button>
          <Button onClick={handleDelete} sx={{ color: "error.main" }} autoFocus>
            删除
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
}

ChannelTableRow.propTypes = {
  item: PropTypes.object,
  manageChannel: PropTypes.func,
  handleOpenModal: PropTypes.func,
  setModalChannelId: PropTypes.func,
  canDrag: PropTypes.bool,
  isDragging: PropTypes.bool,
  dragOverPosition: PropTypes.oneOf(["top", "bottom", null]),
  onDragStart: PropTypes.func,
  onDragOver: PropTypes.func,
  onDrop: PropTypes.func,
  onDragEnd: PropTypes.func,
  onPinTop: PropTypes.func,
};

function renderBalance(type, balance) {
  switch (type) {
    case 1: // OpenAI
      return <span>${balance.toFixed(2)}</span>;
    case 4: // CloseAI
      return <span>¥{balance.toFixed(2)}</span>;
    case 8: // 自定义
      return <span>${balance.toFixed(2)}</span>;
    case 5: // OpenAI-SB
      return <span>¥{(balance / 10000).toFixed(2)}</span>;
    case 10: // AI Proxy
      return <span>{renderNumber(balance)}</span>;
    case 12: // API2GPT
      return <span>¥{balance.toFixed(2)}</span>;
    case 13: // AIGC2D
      return <span>{renderNumber(balance)}</span>;
    case 36: // DeepSeek
      return <span>¥{balance.toFixed(2)}</span>;
    case 44: // SiliconFlow
      return <span>¥{balance.toFixed(2)}</span>;
    default:
      return <span>不支持</span>;
  }
}
