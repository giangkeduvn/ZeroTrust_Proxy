export interface ServiceConfig {
  readonly name: string;
  readonly maxRetries: number;
  readonly revision: number;
}

export function createConfig(overrides: Partial<ServiceConfig> = {}): ServiceConfig {
  return {
    name: overrides.name ?? 'ZeroTrust_Proxy',
    maxRetries: overrides.maxRetries ?? 5,
    revision: overrides.revision ?? 39,
  };
}
