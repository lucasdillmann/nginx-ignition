import RateLimitService from "../RateLimitService"
import UserConfirmation from "../../../core/components/confirmation/UserConfirmation"
import Notification from "../../../core/components/notification/Notification"
import { UnexpectedResponseError } from "../../../core/apiclient/ApiResponse"
import MessageKey from "../../../core/i18n/model/MessageKey.generated"
import { raw } from "../../../core/i18n/I18n"

class DeleteRateLimitAction {
    private readonly service: RateLimitService

    constructor() {
        this.service = new RateLimitService()
    }

    private handleError(error: Error) {
        const title = {
            id: MessageKey.CommonUnableToDelete,
            params: {
                type: MessageKey.CommonRateLimitZone,
            },
        }

        if (error instanceof UnexpectedResponseError) {
            const message = error.response?.body?.message
            if (typeof message === "string") {
                Notification.error(title, raw(message))
                return
            }
        }

        Notification.error(title, MessageKey.CommonUnexpectedErrorTryAgain)
    }

    async execute(id: string): Promise<void> {
        return UserConfirmation.ask(MessageKey.FrontendRatelimitDeleteConfirmation)
            .then(() => this.service.delete(id))
            .then(() =>
                Notification.success(
                    { id: MessageKey.CommonTypeDeleted, params: { type: MessageKey.CommonRateLimitZone } },
                    MessageKey.CommonSuccessMessage,
                ),
            )
            .catch(error => this.handleError(error))
    }
}

export default new DeleteRateLimitAction()
