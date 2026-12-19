module.exports = {
  // The app is exported as static files to out/. The build-export script
  // copies them to where the go binary embeds them from.
  output: 'export',
  images: {
    unoptimized: true,
  },
  async rewrites() {
    if (process.env.NODE_ENV === 'development')
      return [
        {
          source: '/api/:path*',
          destination: 'http://127.0.0.1:9235/api/:path*',
        },
      ];
    else return [];
  },
  generateBuildId: () => 'circuitbreaker-build-id',
};
