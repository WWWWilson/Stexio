
//最近链事件
SELECT
  id,
  event_name,
  tx_hash,
  block_number
FROM chain_events
ORDER BY id DESC
LIMIT 10;

SELECT *
FROM pools  
LIMIT 10;


//单个用户事件
SELECT *
FROM chain_events
WHERE JSON_EXTRACT(payload, '$.user') = '0x...'
ORDER BY block_number DESC;

//检查是否重复扫块
SELECT
  block_number,
  COUNT(*)
FROM chain_events
GROUP BY block_number
HAVING COUNT(*) > 1;
