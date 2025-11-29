import axios from 'axios';

const apiClient = axios.create({
  baseURL: '/api',
  timeout: 10000,
});

export const fetchGroupStats = async (groupName) => {
  const { data } = await apiClient.get(`/stats/group/${groupName}`);
  if (!data.success) {
    throw new Error(data.message || '获取数据失败');
  }
  return data.data;
};

export const fetchAllGroupsStats = async () => {
  const { data } = await apiClient.get('/stats/groups');
  if (!data.success) {
    throw new Error(data.message || '获取数据失败');
  }
  return data.data;
};

export const fetchModelTrend = async (groupName, modelName, hours = 24) => {
  const { data } = await apiClient.get(
    `/trend/${groupName}/${encodeURIComponent(modelName)}?hours=${hours}`
  );
  if (!data.success) {
    throw new Error(data.message || '获取趋势数据失败');
  }
  return data.data;
};

export const healthCheck = async () => {
  const { data } = await apiClient.get('/health');
  return data;
};

export const fetchTimeSeries = async (groupName, minutes = 1) => {
  const { data } = await apiClient.get(
    `/timeseries/${groupName}?minutes=${minutes}`
  );
  if (!data.success) {
    throw new Error(data.message || '获取时序数据失败');
  }
  return data.data;
};
