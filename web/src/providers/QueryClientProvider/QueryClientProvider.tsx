import {
  QueryCache,
  QueryClient,
  QueryClientProvider,
} from '@tanstack/react-query';
import { enqueueSnackbar } from 'notistack';

import i18n from '../../../i18n';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: Infinity,
    },
  },
  // A failed fetch is reported once here, however many components use the
  // query. The query names the message through meta.errorMessage.
  queryCache: new QueryCache({
    onError: (_error, query) => {
      const { errorMessage } = query.meta ?? {};
      if (typeof errorMessage === 'string')
        enqueueSnackbar(i18n.t(errorMessage), { variant: 'error' });
    },
  }),
});

const BottleQueryClientProvider = ({
  children,
}: {
  children: React.ReactNode;
}) => <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>;

export default BottleQueryClientProvider;
