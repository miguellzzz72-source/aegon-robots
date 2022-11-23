import type { ServiceError } from '@aegonrobotics/sdk';
import { toast } from './toast';

export const displayError = (error: ServiceError | null) => {
  if (error) {
    toast.error(error.message);
    console.error(error);
  }
};
