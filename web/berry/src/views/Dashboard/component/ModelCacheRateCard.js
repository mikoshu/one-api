import { useState, useMemo } from 'react';
import PropTypes from 'prop-types';
import {
  Box,
  Button,
  ButtonGroup,
  Grid,
  LinearProgress,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Typography
} from '@mui/material';
import Chart from 'react-apexcharts';
import MainCard from 'ui-component/cards/MainCard';
import SkeletonTotalGrowthBarChart from 'ui-component/cards/Skeleton/TotalGrowthBarChart';
import Label from 'ui-component/Label';
import { gridSpacing } from 'store/constant';
import { getLastSevenDays } from 'utils/chart';
import { renderNumber } from 'utils/common';

const STORAGE_KEY_TIME_RANGE = 'one_api_dashboard_cache_time_range';
const STORAGE_KEY_VIEW_MODE = 'one_api_dashboard_cache_view_mode';

function getCacheColor(rate) {
  if (rate >= 50) return 'success';
  if (rate > 0) return 'info';
  return 'default';
}

const ModelCacheRateCard = ({ isLoading, rawData = [] }) => {
  const [timeRange, setTimeRange] = useState(() => {
    const saved = localStorage.getItem(STORAGE_KEY_TIME_RANGE);
    return saved === 'today' || saved === '7days' ? saved : 'today';
  });

  const [viewMode, setViewMode] = useState(() => {
    const saved = localStorage.getItem(STORAGE_KEY_VIEW_MODE);
    return saved === 'table' || saved === 'chart' ? saved : 'table';
  });

  const handleTimeRangeChange = (nextRange) => {
    setTimeRange(nextRange);
    localStorage.setItem(STORAGE_KEY_TIME_RANGE, nextRange);
  };

  const handleViewModeChange = (nextMode) => {
    setViewMode(nextMode);
    localStorage.setItem(STORAGE_KEY_VIEW_MODE, nextMode);
  };

  const todayStr = useMemo(() => {
    const days = getLastSevenDays();
    return days[days.length - 1];
  }, []);

  const { modelStats, summary } = useMemo(() => {
    const filtered = timeRange === 'today' ? (rawData || []).filter((item) => item.Day === todayStr) : rawData || [];
    const map = new Map();

    let totalRequests = 0;
    let totalPromptTokens = 0;
    let totalCachedTokens = 0;
    let totalCompletionTokens = 0;

    for (const item of filtered) {
      const modelName = item.ModelName || '未知模型';
      const reqCount = Number(item.RequestCount || 0);
      const prompt = Number(item.PromptTokens || 0);
      const cached = Number(item.CachedTokens || 0);
      const completion = Number(item.CompletionTokens || 0);

      totalRequests += reqCount;
      totalPromptTokens += prompt;
      totalCachedTokens += cached;
      totalCompletionTokens += completion;

      if (!map.has(modelName)) {
        map.set(modelName, {
          modelName,
          requestCount: 0,
          promptTokens: 0,
          cachedTokens: 0,
          completionTokens: 0
        });
      }
      const entry = map.get(modelName);
      entry.requestCount += reqCount;
      entry.promptTokens += prompt;
      entry.cachedTokens += cached;
      entry.completionTokens += completion;
    }

    const list = Array.from(map.values()).map((entry) => {
      const cacheRate = entry.promptTokens > 0 ? Math.min(100, (entry.cachedTokens / entry.promptTokens) * 100) : 0;
      return {
        ...entry,
        cacheRate: Number(cacheRate.toFixed(2))
      };
    });

    list.sort((a, b) => b.promptTokens - a.promptTokens || b.requestCount - a.requestCount);

    const overallRate = totalPromptTokens > 0 ? Math.min(100, (totalCachedTokens / totalPromptTokens) * 100) : 0;

    return {
      modelStats: list,
      summary: {
        totalRequests,
        totalPromptTokens,
        totalCachedTokens,
        totalCompletionTokens,
        overallRate: Number(overallRate.toFixed(2))
      }
    };
  }, [rawData, timeRange, todayStr]);

  const chartConfig = useMemo(() => {
    return {
      height: Math.max(300, modelStats.length * 48 + 90),
      type: 'bar',
      options: {
        colors: ['#00E396', '#008FFB'],
        chart: {
          id: 'model-cache-rate-chart',
          toolbar: {
            show: false
          }
        },
        plotOptions: {
          bar: {
            horizontal: true,
            borderRadius: 4,
            barHeight: '50%',
            dataLabels: {
              position: 'top'
            }
          }
        },
        dataLabels: {
          enabled: true,
          formatter: function (val) {
            return val + '%';
          },
          offsetX: 28,
          style: {
            fontSize: '12px',
            colors: ['#364152']
          }
        },
        xaxis: {
          categories: modelStats.map((m) => m.modelName),
          min: 0,
          max: 100,
          labels: {
            formatter: function (val) {
              return val + '%';
            }
          }
        },
        grid: {
          strokeDashArray: 4
        },
        tooltip: {
          theme: 'dark',
          y: {
            formatter: function (val, { dataPointIndex }) {
              const item = modelStats[dataPointIndex];
              if (!item) return val + '%';
              return `${val}% (缓存: ${renderNumber(item.cachedTokens)} / 提示: ${renderNumber(item.promptTokens)})`;
            }
          }
        }
      },
      series: [
        {
          name: '缓存率',
          data: modelStats.map((m) => m.cacheRate)
        }
      ]
    };
  }, [modelStats]);

  if (isLoading) {
    return <SkeletonTotalGrowthBarChart />;
  }

  return (
    <MainCard>
      <Grid container spacing={gridSpacing}>
        <Grid item xs={12}>
          <Stack
            direction={{ xs: 'column', sm: 'row' }}
            alignItems={{ xs: 'flex-start', sm: 'center' }}
            justifyContent="space-between"
            spacing={2}
          >
            <Stack direction="row" alignItems="center" spacing={1.5}>
              <Typography variant="h3">各模型缓存率</Typography>
              <Label color={getCacheColor(summary.overallRate)} variant="soft">
                总缓存率：{summary.overallRate.toFixed(1)}%
              </Label>
            </Stack>

            <Stack direction="row" spacing={1.5} flexWrap="wrap">
              <ButtonGroup size="small" variant="outlined">
                <Button
                  variant={timeRange === 'today' ? 'contained' : 'outlined'}
                  onClick={() => handleTimeRangeChange('today')}
                >
                  今日
                </Button>
                <Button
                  variant={timeRange === '7days' ? 'contained' : 'outlined'}
                  onClick={() => handleTimeRangeChange('7days')}
                >
                  近7日
                </Button>
              </ButtonGroup>

              <ButtonGroup size="small" variant="outlined">
                <Button
                  variant={viewMode === 'table' ? 'contained' : 'outlined'}
                  onClick={() => handleViewModeChange('table')}
                >
                  列表
                </Button>
                <Button
                  variant={viewMode === 'chart' ? 'contained' : 'outlined'}
                  onClick={() => handleViewModeChange('chart')}
                >
                  图表
                </Button>
              </ButtonGroup>
            </Stack>
          </Stack>
        </Grid>

        {modelStats.length === 0 ? (
          <Grid item xs={12}>
            <Box
              sx={{
                minHeight: '200px',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center'
              }}
            >
              <Typography variant="h4" color={'#697586'}>
                暂无模型调用数据
              </Typography>
            </Box>
          </Grid>
        ) : viewMode === 'chart' ? (
          <Grid item xs={12}>
            <Chart {...chartConfig} />
          </Grid>
        ) : (
          <Grid item xs={12}>
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>模型</TableCell>
                    <TableCell align="right">请求次数</TableCell>
                    <TableCell align="right">提示 Token</TableCell>
                    <TableCell align="right">缓存 Token</TableCell>
                    <TableCell align="right">补全 Token</TableCell>
                    <TableCell sx={{ minWidth: 180 }}>缓存命中率</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {modelStats.map((row) => (
                    <TableRow key={row.modelName} hover>
                      <TableCell>
                        <Label color="primary" variant="outlined">
                          {row.modelName}
                        </Label>
                      </TableCell>
                      <TableCell align="right">{row.requestCount.toLocaleString()}</TableCell>
                      <TableCell align="right">{row.promptTokens.toLocaleString()}</TableCell>
                      <TableCell align="right">{row.cachedTokens.toLocaleString()}</TableCell>
                      <TableCell align="right">{row.completionTokens.toLocaleString()}</TableCell>
                      <TableCell>
                        <Stack direction="row" alignItems="center" spacing={1.5}>
                          <Box sx={{ width: '100%', mr: 0.5 }}>
                            <LinearProgress
                              variant="determinate"
                              value={row.cacheRate}
                              color={row.cacheRate >= 50 ? 'success' : 'primary'}
                              sx={{ height: 8, borderRadius: 4 }}
                            />
                          </Box>
                          <Box sx={{ minWidth: 58, textAlign: 'right' }}>
                            <Label
                              color={getCacheColor(row.cacheRate)}
                              variant={row.cacheRate > 0 ? 'soft' : 'outlined'}
                            >
                              {row.cacheRate.toFixed(1)}%
                            </Label>
                          </Box>
                        </Stack>
                      </TableCell>
                    </TableRow>
                  ))}
                  <TableRow sx={{ backgroundColor: 'rgba(0, 0, 0, 0.02)' }}>
                    <TableCell>
                      <Typography variant="subtitle2" fontWeight={700}>
                        合计 ({modelStats.length} 个模型)
                      </Typography>
                    </TableCell>
                    <TableCell align="right">
                      <Typography variant="subtitle2" fontWeight={700}>
                        {summary.totalRequests.toLocaleString()}
                      </Typography>
                    </TableCell>
                    <TableCell align="right">
                      <Typography variant="subtitle2" fontWeight={700}>
                        {summary.totalPromptTokens.toLocaleString()}
                      </Typography>
                    </TableCell>
                    <TableCell align="right">
                      <Typography variant="subtitle2" fontWeight={700}>
                        {summary.totalCachedTokens.toLocaleString()}
                      </Typography>
                    </TableCell>
                    <TableCell align="right">
                      <Typography variant="subtitle2" fontWeight={700}>
                        {summary.totalCompletionTokens.toLocaleString()}
                      </Typography>
                    </TableCell>
                    <TableCell>
                      <Stack direction="row" alignItems="center" spacing={1.5}>
                        <Box sx={{ width: '100%', mr: 0.5 }}>
                          <LinearProgress
                            variant="determinate"
                            value={summary.overallRate}
                            color={summary.overallRate >= 50 ? 'success' : 'primary'}
                            sx={{ height: 8, borderRadius: 4 }}
                          />
                        </Box>
                        <Box sx={{ minWidth: 58, textAlign: 'right' }}>
                          <Label color={getCacheColor(summary.overallRate)} variant="filled">
                            {summary.overallRate.toFixed(1)}%
                          </Label>
                        </Box>
                      </Stack>
                    </TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </TableContainer>
          </Grid>
        )}
      </Grid>
    </MainCard>
  );
};

ModelCacheRateCard.propTypes = {
  isLoading: PropTypes.bool,
  rawData: PropTypes.array
};

export default ModelCacheRateCard;
