import type {AxiosProgressEvent} from 'axios'
import {request} from '../request'
import {APK_UPLOAD_TIMEOUT_MS} from '../constants/apk-upload-timeout'
import type {StaticSiteDeployApi} from './official-site-deploy'
import type {
    CompleteStaticSiteFileUploadRes,
    DeployStaticSiteZipRes,
    GetStaticSiteDeployInfoRes,
    InitStaticSiteFileUploadRes,
    SaveStaticSiteDeployCfgRes,
    UploadStaticSiteFileChunkRes,
} from './official-site-deploy'

/** App 包独立官网部署 API（与全局 /officialSiteDeploy 数据隔离） */
export function createAppPkgOfficialSiteDeployApi(packageName: string): StaticSiteDeployApi {
    const pkg = packageName.trim()
    return {
        getDeployInfo: () => request.post<GetStaticSiteDeployInfoRes>(
            '/appPkg/getAppPkgOfficialSiteDeployInfo',
            {packageName: pkg},
        ),
        saveMapping: (domain, deployPath) => request.post<SaveStaticSiteDeployCfgRes>(
            '/appPkg/saveAppPkgOfficialSiteDeployCfg',
            {packageName: pkg, domain, deployPath},
        ),
        deployZip: (file, onUploadProgress) => {
            const formData = new FormData()
            formData.append('file', file)
            return request.post<DeployStaticSiteZipRes>(
                `/appPkg/deployAppPkgOfficialSiteZip?packageName=${encodeURIComponent(pkg)}`,
                formData,
                {
                timeout: 0,
                onUploadProgress: (event: AxiosProgressEvent) => {
                    if (!onUploadProgress || !event.total) {
                        return
                    }
                    onUploadProgress(Math.min(100, Math.round((event.loaded * 100) / event.total)))
                },
            },
            )
        },
        initFileUpload: (fileName, fileSize) => request.post<InitStaticSiteFileUploadRes>(
            '/appPkg/initAppPkgOfficialSiteFileUpload',
            {packageName: pkg, fileName, fileSize},
        ),
        uploadFileChunk: (uploadId, chunkIndex, chunk, fileName, onUploadProgress) => {
            const formData = new FormData()
            formData.append('file', chunk, fileName)
            return request.post<UploadStaticSiteFileChunkRes>(
                `/appPkg/uploadAppPkgOfficialSiteFileChunk?packageName=${encodeURIComponent(pkg)}`,
                formData,
                {
                    timeout: APK_UPLOAD_TIMEOUT_MS,
                    headers: {
                        'X-Upload-Id': uploadId,
                        'X-Chunk-Index': String(chunkIndex),
                    },
                    onUploadProgress: (event: AxiosProgressEvent) => {
                        if (!onUploadProgress || !event.total) {
                            return
                        }
                        onUploadProgress(Math.min(100, Math.round((event.loaded * 100) / event.total)))
                    },
                },
            )
        },
        completeFileUpload: (uploadId) => request.post<CompleteStaticSiteFileUploadRes>(
            '/appPkg/completeAppPkgOfficialSiteFileUpload',
            {packageName: pkg, uploadId},
            {timeout: APK_UPLOAD_TIMEOUT_MS},
        ),
        abortFileUpload: (uploadId) => request.post<void>(
            '/appPkg/abortAppPkgOfficialSiteFileUpload',
            {packageName: pkg, uploadId},
        ),
    }
}