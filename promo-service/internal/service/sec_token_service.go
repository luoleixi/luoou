package service

import (
	"crypto/md5"
	"fmt"
	"github.com/gin-gonic/gin"
	"luoou/infra-client/common/apperr"
	"time"
)

func (s *PromoService) GenerateSeckillToken(c *gin.Context, userId string, promoId string) (string, error) {
	activeKey := fmt.Sprintf("seckill:active:%s", promoId)
	val, err := s.repo.Rdb.RDB.Get(c, activeKey).Result()
	if err != nil || val != "1" {
		return "", apperr.Newf(apperr.ErrClientBadParam, "活动尚未开始或已结束")
	}
	salt := s.seckill.TokenSalt
	rawStr := fmt.Sprintf("user_%s_promo_%s_salt_%s", userId, promoId, salt)
	token := fmt.Sprintf("%x", md5.Sum([]byte(rawStr)))
	tokenKey := fmt.Sprintf("seckill:url_token:%s:%s", userId, promoId)
	if err := s.repo.Rdb.RDB.Set(c, tokenKey, token, 60*time.Second).Err(); err != nil {
		return "", apperr.Newf(apperr.ErrInternalSystem, "生成Token 失败")
	}
	return token, nil
}
