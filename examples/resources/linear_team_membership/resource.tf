resource "linear_team_membership" "alice" {
  team_id = linear_team.platform.id
  user_id = data.linear_user.alice.id
  owner   = true
}
