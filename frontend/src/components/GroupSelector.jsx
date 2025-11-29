import React from 'react';
import { RadioGroup, Radio, Card, Typography } from '@douyinfe/semi-ui';

const { Text } = Typography;

const GroupSelector = ({ groups, selected, onChange }) => {
  return (
    <Card
      style={{
        marginBottom: '24px',
        border: '1px solid var(--semi-color-border)'
      }}
      bodyStyle={{ padding: '16px' }}
    >
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: '16px' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
          <Text strong style={{ color: 'var(--semi-color-text-1)' }}>令牌分组:</Text>
          <RadioGroup
            type="button"
            value={selected}
            onChange={(e) => onChange(e.target.value)}
            buttonSize="large"
          >
            {groups.map(group => (
              <Radio key={group} value={group}>{group}</Radio>
            ))}
          </RadioGroup>
        </div>
        <Text type="tertiary" size="small">
          最后更新: {new Date().toLocaleTimeString('zh-CN')}
        </Text>
      </div>
    </Card>
  );
};

export default GroupSelector;
