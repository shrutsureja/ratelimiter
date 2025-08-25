I have to build a rate limiter in golang that can work with redis. so that we can use it distributed and across multiple instances of our application. The rate limiter should allow a certain number of requests per time window, and it should be able to reset the count after the time window expires. And in the mean time it will queue the requests that exceed the limit in a channel or memory queue.

Here is the sample production code for a rate limiter using 'rate-limite-flexible' package in nestjs


```typescript

import { Inject, Injectable, Logger } from '@nestjs/common';
import { ConfigType } from '@nestjs/config';
import { RateLimiterMemory, RateLimiterQueue, RateLimiterRedis } from 'rate-limiter-flexible';
import { Redis } from 'ioredis';
import { CustomProvidesTokens, Role } from '../../config';
import commonConfig from '../../config/config-list/common.config';

@Injectable()
export class ThrottlerService {
  private readonly logger = new Logger(ThrottlerService.name);

  private limiters: Record<
    string,
    {
      limiterKey: string;
      redisLimiter?: RateLimiterRedis;
      memoryLimiter?: RateLimiterMemory;
      queueLimiter: RateLimiterQueue;
      waitUntilThrottlerIsEmpty: () => Promise<void>;
    }
  > = {};

  constructor(
    /** Dynamic redis instance, passed from module providers */
    @Inject(CustomProvidesTokens.REDIS_INSTANCE_DEFAULT_TOKEN)
    private readonly redisInstance: Redis,
    @Inject(commonConfig.KEY)
    private readonly commonConfigurations: ConfigType<typeof commonConfig>,
  ) {}

  async createInstance(identifier: string, tpu: number = this.commonConfigurations.DEFAULT_TPU, role: Role) {
    const limiterKey = this.generateLimiterId(identifier, role);
    const redisLimiter = new RateLimiterRedis({
      points: tpu * 0.9,
      duration: 1, // unit is seconds
      storeClient: this.redisInstance,
    });
    const queueLimiter = new RateLimiterQueue(redisLimiter);
    const waitUntilThrottlerIsEmpty = this.generateWaitUntilThrottlerIsEmptyFn(identifier, role);
    this.limiters[limiterKey] = { limiterKey, redisLimiter, queueLimiter, waitUntilThrottlerIsEmpty };
  }

  async createInMemoryInstance(identifier: string, limit: number, role: Role) {
    const limiterKey = this.generateLimiterId(identifier, role);
    const memoryLimiter = new RateLimiterMemory({
      points: limit,
      duration: 1, // unit is seconds
    });
    const queueLimiter = new RateLimiterQueue(memoryLimiter);
    const waitUntilThrottlerIsEmpty = this.generateWaitUntilThrottlerIsEmptyFn(identifier, role);
    this.limiters[limiterKey] = { limiterKey, memoryLimiter, queueLimiter, waitUntilThrottlerIsEmpty };
  }

  async updateInstance(identifier: string, tpu: number, role: Role) {
    const limiterKey = this.generateLimiterId(identifier, role);
    if (!this.limiters[limiterKey]) {
      await this.createInstance(identifier, tpu, role);
      return;
    }
    this.limiters[limiterKey].redisLimiter.points = tpu;
    this.logger.debug({ data: { limiterKey } }, 'updateInstance() : throttler instance updated');
  }

  async deleteInstance(identifier: string, role: Role) {
    const limiterKey = this.generateLimiterId(identifier, role);
    if (!this.limiters[limiterKey]) {
      this.logger.warn(
        { data: { limiterKey } },
        'deleteInstance() : throttler instance not found for this phone number',
      );
      return;
    }
    delete this.limiters[limiterKey];
    this.logger.debug({ data: { limiterKey } }, 'deleteInstance() : throttler instance deleted');
  }

  async execute(identifier: string, fn: () => PromiseLike<unknown>, role: Role) {
    const limiterKey = this.generateLimiterId(identifier, role);
    await this.limiters[limiterKey].queueLimiter.removeTokens(1, limiterKey);
    await fn();
  }

  generateWaitUntilThrottlerIsEmptyFn(identifier: string, role: Role): () => Promise<void> {
    const limiterKey = this.generateLimiterId(identifier, role);
    return () =>
      new Promise((resolve) => {
        let completionCheckCount = 0;
        const interval = setInterval(async () => {
          const limiterInstance = this.limiters[limiterKey];
          const limiterInfo = await limiterInstance?.redisLimiter?.get(limiterInstance?.limiterKey);
          if (!limiterInstance || !limiterInfo || limiterInfo?.consumedPoints === 0) {
            completionCheckCount += 1;
          } else {
            completionCheckCount = 0;
          }
          if (completionCheckCount >= 5) {
            // Stopping will take minimum 1500 milliseconds to get completed
            clearInterval(interval);
            resolve(null);
          }
        }, 300);
      });
  }

  async stopAllInstances() {
    this.logger.log('stopAllInstances : stopping all throttler Instances');
    try {
      await Promise.all(
        Object.entries(this.limiters || {}).map(async ([limiterKey, limiter]) => {
          await limiter.waitUntilThrottlerIsEmpty();
          delete this.limiters[limiterKey];
        }),
      );
      this.logger.log('stopAllInstances : all throttler Instances stopped');
    } catch (error) {
      this.logger.log({ data: { error } }, 'stopAllInstances : error');
    }
  }

  generateLimiterId(identifier: string, role: Role) {
    if (role) {
      return `${role}-{${identifier}}`;
    }
    return `limiter-{${identifier}}`;
  }
} 
```