'use client';

/**
 * Token Debug Page
 * Shows decoded JWT token information to help debug authentication issues
 */

import { useState, useEffect } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { getAccessToken } from '@/lib/token-manager';

function decodeJWT(token) {
  try {
    const parts = token.split('.');
    if (parts.length !== 3) {
      return { error: 'Invalid JWT format' };
    }
    
    const payload = JSON.parse(atob(parts[1]));
    return payload;
  } catch (error) {
    return { error: error.message };
  }
}

export default function DebugTokenPage() {
  const [tokenInfo, setTokenInfo] = useState(null);

  useEffect(() => {
    const token = getAccessToken();
    if (token) {
      const decoded = decodeJWT(token);
      setTokenInfo({
        raw: token,
        decoded: decoded,
        hasFleetId: !!decoded.fleet_id,
        hasRole: !!decoded.role,
        isFleetManager: decoded.role === 'fleet_manager'
      });
    } else {
      setTokenInfo({ error: 'No token found' });
    }
  }, []);

  if (!tokenInfo) {
    return <div>Loading...</div>;
  }

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold">JWT Token Debug</h1>
      
      <Card>
        <CardHeader>
          <CardTitle>Token Information</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          {tokenInfo.error ? (
            <div className="text-red-600">Error: {tokenInfo.error}</div>
          ) : (
            <>
              <div>
                <p className="text-sm font-medium text-gray-500">Has Fleet ID</p>
                <p className={tokenInfo.hasFleetId ? 'text-green-600' : 'text-red-600'}>
                  {tokenInfo.hasFleetId ? '✓ Yes' : '✗ No'}
                </p>
              </div>
              
              <div>
                <p className="text-sm font-medium text-gray-500">Has Role</p>
                <p className={tokenInfo.hasRole ? 'text-green-600' : 'text-red-600'}>
                  {tokenInfo.hasRole ? '✓ Yes' : '✗ No'}
                </p>
              </div>
              
              <div>
                <p className="text-sm font-medium text-gray-500">Is Fleet Manager</p>
                <p className={tokenInfo.isFleetManager ? 'text-green-600' : 'text-red-600'}>
                  {tokenInfo.isFleetManager ? '✓ Yes' : '✗ No'}
                </p>
              </div>
              
              <div>
                <p className="text-sm font-medium text-gray-500 mb-2">Decoded Token</p>
                <pre className="text-xs bg-gray-50 p-4 rounded overflow-auto max-h-96">
                  {JSON.stringify(tokenInfo.decoded, null, 2)}
                </pre>
              </div>
              
              <div>
                <p className="text-sm font-medium text-gray-500 mb-2">Raw Token (first 100 chars)</p>
                <pre className="text-xs bg-gray-50 p-4 rounded overflow-auto">
                  {tokenInfo.raw.substring(0, 100)}...
                </pre>
              </div>
            </>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
