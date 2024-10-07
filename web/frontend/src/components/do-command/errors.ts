import { ConnectError } from '@aegonrobotics/sdk';

export const isUnimplementedError = (error: unknown) => {
  return (
    error instanceof ConnectError &&
    error.message.includes('DoCommand unimplemented')
  );
};
