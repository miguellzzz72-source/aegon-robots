import type { Client } from '@aegonrobotics/sdk';
import { currentWritable } from '@threlte/core';

export const client = currentWritable<Client>(null!);
