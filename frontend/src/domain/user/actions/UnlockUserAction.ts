import UserService from "../UserService"
import UserConfirmation from "../../../core/components/confirmation/UserConfirmation"
import Notification from "../../../core/components/notification/Notification"
import MessageKey from "../../../core/i18n/model/MessageKey.generated"

class UnlockUserAction {
    private readonly service: UserService

    constructor() {
        this.service = new UserService()
    }

    async execute(userId: string): Promise<boolean> {
        return UserConfirmation.ask(MessageKey.FrontendUserUnlockConfirmation)
            .then(() => this.service.unlock(userId))
            .then(() => {
                Notification.success(MessageKey.FrontendUserUnlockedTitle, MessageKey.CommonSuccessMessage)
                return true
            })
            .catch(() => {
                Notification.error(MessageKey.CommonThatDidntWork, MessageKey.CommonUnexpectedErrorTryAgain)
                return false
            })
    }
}

export default new UnlockUserAction()
