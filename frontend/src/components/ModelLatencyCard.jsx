import React, { useEffect, useState } from 'react';
import { Card, Avatar, Tag, Tooltip, Typography } from '@douyinfe/semi-ui';
import { IconActivity } from '@douyinfe/semi-icons';

const { Text } = Typography;

const ModelLatencyCard = ({ model, updateKey }) => {
  const [animateClass, setAnimateClass] = useState('');

  // 数据更新时触发动画
  useEffect(() => {
    if (updateKey > 0) {
      setAnimateClass('animate-number-update');
      const timer = setTimeout(() => setAnimateClass(''), 400);
      return () => clearTimeout(timer);
    }
  }, [updateKey]);

  const getLatencyColor = (latency) => {
    if (latency < 0.5) return 'green';    // 小于0.5秒
    if (latency < 1.0) return 'orange';   // 小于1秒
    if (latency < 2.0) return 'amber';    // 小于2秒
    return 'red';                         // 大于等于2秒
  };

  return (
    <Card
      className="card-hover-effect"
      style={{
        border: '1px solid var(--semi-color-border)',
        borderRadius: '12px',
      }}
      bodyStyle={{ padding: '24px' }}
    >
      {/* 模型名称区域 */}
      <div style={{ display: 'flex', alignItems: 'start', marginBottom: '20px' }}>
        <Avatar color="blue" size="default" style={{ flexShrink: 0 }}>
          <IconActivity />
        </Avatar>
        <Tooltip content={model.model_name} position="top">
          <Text
            strong
            style={{
              marginLeft: '14px',
              fontSize: '16px',
              overflow: 'hidden',
              textOverflow: 'ellipsis',
              display: '-webkit-box',
              WebkitLineClamp: 2,
              WebkitBoxOrient: 'vertical',
              lineHeight: '1.5',
            }}
          >
            {model.model_name}
          </Text>
        </Tooltip>
      </div>

      <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
        {/* 平均延迟 */}
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <Text style={{ fontSize: '14px', color: 'var(--semi-color-text-2)' }}>平均延迟</Text>
          <Tag
            color={getLatencyColor(model.avg_latency_sec)}
            size="large"
            className={animateClass}
            style={{
              fontFamily: 'monospace',
              fontSize: '16px',
              fontWeight: 600,
              padding: '6px 12px'
            }}
          >
            {model.avg_latency_sec.toFixed(2)} s
          </Tag>
        </div>

        {/* 最小/最大延迟 */}
        <div style={{
          display: 'grid',
          gridTemplateColumns: '1fr 1fr',
          gap: '12px',
          paddingTop: '16px',
          borderTop: '1px solid var(--semi-color-border)'
        }}>
          <div>
            <Text style={{ fontSize: '14px', color: 'var(--semi-color-text-2)', display: 'block', marginBottom: '6px' }}>
              最小
            </Text>
            <Text className={animateClass} style={{ fontFamily: 'monospace', fontSize: '15px', fontWeight: 500 }}>
              {model.min_latency_sec.toFixed(2)} s
            </Text>
          </div>
          <div>
            <Text style={{ fontSize: '14px', color: 'var(--semi-color-text-2)', display: 'block', marginBottom: '6px' }}>
              最大
            </Text>
            <Text className={animateClass} style={{ fontFamily: 'monospace', fontSize: '15px', fontWeight: 500 }}>
              {model.max_latency_sec.toFixed(2)} s
            </Text>
          </div>
        </div>

        {/* 调用次数 */}
        <div style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          paddingTop: '16px',
          borderTop: '1px solid var(--semi-color-border)'
        }}>
          <Text style={{ fontSize: '14px', color: 'var(--semi-color-text-2)' }}>调用次数</Text>
          <Text className={animateClass} strong style={{ fontSize: '16px' }}>
            {model.total_calls.toLocaleString()}
          </Text>
        </div>
      </div>
    </Card>
  );
};

export default ModelLatencyCard;
