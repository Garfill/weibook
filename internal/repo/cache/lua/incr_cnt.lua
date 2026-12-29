-- hincrby key field num


local key = KEYS[1]
local cntKey = ARGV[1]
local num = tonumber(ARGV[2])

local exists = redis.call("EXISTS", key)
-- 判断当前redis有这个hash key
-- 否则有可能是，之前已经过期/只有db有但是redis没有
if exists == 1 then
    redis.call("HINCRBY", key, cntKey, num)
    return 1
else
    return 0
end

