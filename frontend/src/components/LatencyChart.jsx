import React, { useState, useEffect } from 'react';
import { Card, Spin, Empty, Toast, Typography } from '@douyinfe/semi-ui';
import { VChart } from '@visactor/react-vchart';
import dayjs from 'dayjs';
import { fetchTimeSeries } from '../api/client';

const { Title } = Typography;

const LatencyChart = ({ groupName }) => {
  const [chartData, setChartData] = useState([]);
  const [modelColors, setModelColors] = useState({});
  const [loading, setLoading] = useState(true);

  // 预定义15种高对比度颜色
  const colorPalette = [
    '#5B8FF9', '#5AD8A6', '#5D7092', '#F6BD16', '#E86452',
    '#6DC8EC', '#945FB9', '#FF9845', '#1E9493', '#FF99C3',
    '#C9CDD4', '#DDA0DD', '#F4A460', '#87CEEB', '#98D98E'
  ];

  useEffect(() => {
    if (!groupName) return;

    // 首次加载
    loadTimeSeries();

    // 每10秒刷新一次
    const interval = setInterval(loadTimeSeries, 10000);
    return () => clearInterval(interval);
  }, [groupName]);

  const loadTimeSeries = async () => {
    try {
      const data = await fetchTimeSeries(groupName, 10);

      if (!data || !data.points || data.points.length === 0) {
        setChartData([]);
        setModelColors({});
        setLoading(false);
        return;
      }

      // 转换数据格式
      // 原始: [{timestamp, models: {modelA: 1.2, modelB: 2.3}}, ...]
      // 目标: [{model: 'modelA', time: timestamp, latency: 1.2}, ...]
      const flatData = [];
      const allModels = new Set();

      data.points.forEach(point => {
        Object.entries(point.models).forEach(([modelName, latency]) => {
          allModels.add(modelName);
          flatData.push({
            model: modelName,
            time: new Date(point.timestamp).getTime(), // 转换为时间戳数值
            latency: latency, // 已经是秒
          });
        });
      });

      // 为每个模型分配颜色
      const colors = {};
      Array.from(allModels).sort().forEach((model, index) => {
        colors[model] = colorPalette[index % colorPalette.length];
      });

      setModelColors(colors);
      setChartData(flatData);
      setLoading(false);
    } catch (error) {
      Toast.error('加载时序数据失败: ' + error.message);
      setChartData([]);
      setModelColors({});
      setLoading(false);
    }
  };

  // 计算X轴范围：固定显示10分钟
  const now = new Date();
  const tenMinutesAgo = new Date(now.getTime() - 10 * 60 * 1000);

  const spec = {
    type: 'line',
    data: [{ values: chartData }],
    xField: 'time',
    yField: 'latency',
    seriesField: 'model', // 关键: 按模型分组显示多条折线
    line: {
      style: {
        lineWidth: 2,
        curveType: 'monotone'
      }
    },
    point: {
      visible: true,
      style: {
        size: 4,
        stroke: '#fff',
        lineWidth: 1
      }
    },
    axes: [
      {
        orient: 'bottom',
        type: 'time',
        min: tenMinutesAgo.getTime(),
        max: now.getTime(),
        nice: false,
        title: {
          visible: true,
          text: '时间',
          style: {
            fontSize: 13,
            fill: 'var(--semi-color-text-1)',
            fontWeight: 500
          }
        },
        label: {
          formatMethod: (val) => dayjs(val).format('HH:mm:ss'),
          style: {
            fontSize: 12,
            fill: 'var(--semi-color-text-2)'
          }
        },
        grid: {
          visible: true,
          style: {
            stroke: 'var(--semi-color-border)',
            lineWidth: 1,
            lineDash: [4, 4]
          }
        }
      },
      {
        orient: 'left',
        type: 'linear',
        title: {
          visible: true,
          text: '延迟 (秒)',
          style: {
            fontSize: 13,
            fill: 'var(--semi-color-text-1)',
            fontWeight: 500
          }
        },
        label: {
          formatMethod: (val) => val.toFixed(2) + 's',
          style: {
            fontSize: 12,
            fill: 'var(--semi-color-text-2)'
          }
        },
        grid: {
          visible: true,
          style: {
            stroke: 'var(--semi-color-border)',
            lineWidth: 1,
            lineDash: [4, 4]
          }
        }
      }
    ],
    color: {
      type: 'ordinal',
      range: Object.values(modelColors),
      domain: Object.keys(modelColors)
    },
    legends: {
      visible: true,
      orient: 'right',
      maxRow: 20,
      item: {
        label: {
          style: {
            fontSize: 12
          }
        }
      }
    },
    tooltip: {
      mark: {
        title: {
          value: (datum) => datum.model
        },
        content: [
          {
            key: '时间',
            value: (datum) => dayjs(datum.time).format('HH:mm:ss')
          },
          {
            key: '延迟',
            value: (datum) => datum.latency.toFixed(2) + ' s'
          }
        ]
      }
    },
    animation: true,
    animationAppear: {
      line: {
        type: 'clipIn',
        duration: 800,
        easing: 'cubicOut'
      },
      point: {
        type: 'fadeIn',
        duration: 400,
        delay: 600
      }
    },
    crosshair: {
      xField: {
        visible: true,
        line: {
          type: 'line',
          style: {
            stroke: '#667EEA',
            opacity: 0.5
          }
        }
      }
    }
  };

  return (
    <Card
      className="card-hover-effect"
      style={{
        marginTop: '24px',
        border: '1px solid var(--semi-color-border)',
        borderRadius: '12px'
      }}
      bodyStyle={{ padding: '24px' }}
    >
      <Title heading={5} style={{ marginBottom: '20px', fontSize: '18px' }}>
        模型延迟分布（最近10分钟）
      </Title>

      {loading ? (
        <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '420px' }}>
          <Spin size="large" />
        </div>
      ) : chartData.length > 0 ? (
        <div style={{ height: '420px' }}>
          <VChart spec={spec} option={{ theme: 'light' }} />
        </div>
      ) : (
        <Empty
          description="暂无时序数据，请等待数据采集..."
          style={{ padding: '60px 0' }}
        />
      )}
    </Card>
  );
};

export default LatencyChart;
