self: {
  config,
  lib,
  pkgs,
  ...
}: let
  cfg = config.services.vikunja-discord;
in {
  options.services.vikunja-discord = {
    enable = lib.mkEnableOption "Vikunja to Discord webhook relay";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
      defaultText = lib.literalExpression "vikunja-discord.packages.\${system}.default";
      description = "Package to use.";
    };

    listenAddress = lib.mkOption {
      type = lib.types.str;
      default = "127.0.0.1";
      description = "Address to listen on.";
    };

    port = lib.mkOption {
      type = lib.types.port;
      default = 8090;
      description = "Port to listen on.";
    };

    vikunjaUrl = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      example = "https://vikunja.example.com";
      description = "Vikunja frontend base URL, used to link tasks in messages.";
    };

    environmentFile = lib.mkOption {
      type = lib.types.path;
      description = ''
        Environment file with secrets. Must set `DISCORD_WEBHOOK_URL`.
        May set `VIKUNJA_WEBHOOK_SECRET` to verify request signatures
        (must match the secret configured on the Vikunja webhook).
      '';
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services.vikunja-discord = {
      description = "Vikunja to Discord webhook relay";
      wantedBy = ["multi-user.target"];
      after = ["network-online.target"];
      wants = ["network-online.target"];

      environment =
        {LISTEN_ADDR = "${cfg.listenAddress}:${toString cfg.port}";}
        // lib.optionalAttrs (cfg.vikunjaUrl != null) {VIKUNJA_URL = cfg.vikunjaUrl;};

      serviceConfig = {
        ExecStart = lib.getExe cfg.package;
        EnvironmentFile = cfg.environmentFile;
        Restart = "on-failure";
        RestartSec = 5;

        DynamicUser = true;
        CapabilityBoundingSet = "";
        LockPersonality = true;
        MemoryDenyWriteExecute = true;
        NoNewPrivileges = true;
        PrivateDevices = true;
        PrivateTmp = true;
        ProtectClock = true;
        ProtectControlGroups = true;
        ProtectHome = true;
        ProtectHostname = true;
        ProtectKernelLogs = true;
        ProtectKernelModules = true;
        ProtectKernelTunables = true;
        ProtectProc = "invisible";
        ProtectSystem = "strict";
        RestrictAddressFamilies = ["AF_INET" "AF_INET6" "AF_UNIX"];
        RestrictNamespaces = true;
        RestrictRealtime = true;
        RestrictSUIDSGID = true;
        SystemCallArchitectures = "native";
        SystemCallFilter = ["@system-service" "~@privileged @resources"];
        UMask = "0077";
      };
    };
  };
}
