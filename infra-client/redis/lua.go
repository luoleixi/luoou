package redis

//import 	"github.com/redis/go-redis/v9"

const LuaSeckillStock = `
    -- 1. 时间区间校验 (原子校验)
    local now = tonumber(ARGV[2])
    local st  = tonumber(ARGV[3])
    local et  = tonumber(ARGV[4])
    
    if now < st or now > et then
        return -2
    end

    -- 2. 重复下单校验
    if redis.call('sismember', KEYS[2], ARGV[1]) == 1 then
       return -1
    end

    -- 3. 库存校验与扣减
    local stock = tonumber(redis.call('get', KEYS[1]))
    if not stock or stock <= 0 then
       return 0
    end 

    redis.call('decr', KEYS[1])
    redis.call('sadd', KEYS[2], ARGV[1])
    return 1
`

const IncrStock = `
	local removed = redis.call('SREM', KEYS[2], ARGV[1])
	if removed == 1 then
		redis.call('INCRBY', KEYS[1], ARGV[2])
		return 1 
	end 
	return 0
`
