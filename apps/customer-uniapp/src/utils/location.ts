export interface Coords {
  lat: number
  lng: number
}

// 获取当前位置；未授权、定位失败或超时时返回 null，由调用方降级为默认排序。
export function getCurrentLocation(): Promise<Coords | null> {
  return new Promise((resolve) => {
    // #ifdef H5
    if (typeof navigator === 'undefined' || !navigator.geolocation) {
      resolve(null)
      return
    }
    navigator.geolocation.getCurrentPosition(
      (position) => resolve({ lat: position.coords.latitude, lng: position.coords.longitude }),
      () => resolve(null),
      { enableHighAccuracy: false, timeout: 6000, maximumAge: 60000 },
    )
    // #endif
    // #ifndef H5
    uni.getLocation({
      type: 'gcj02',
      success: (res) => resolve({ lat: res.latitude, lng: res.longitude }),
      fail: () => resolve(null),
    })
    // #endif
  })
}
