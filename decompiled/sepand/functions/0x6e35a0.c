// rea decompile_all
// name: main.(*NativeServer).monitor
// address: 0x6e35a0
// body: available
// range: 0x6e35a0-0x6e3972 inclusive
// range: 0x6e3981-0x6e39a8 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___NativeServer__monitor(main_NativeServer *n,string status)

{
  uint8 *puVar1;
  int iVar2;
  main_GoConfig c;
  main_GoConfig c_00;
  string ~r0;
  string ~r0_00;
  int *piVar3;
  char extraout_AL;
  undefined8 *extraout_RAX;
  int extraout_RAX_00;
  int *piVar4;
  int *piVar5;
  int extraout_RAX_01;
  main_NativeServer *pmVar6;
  int iVar7;
  main_NativeServer *pmVar8;
  int *piVar9;
  sdword sVar10;
  map_string_interface___ in_RBX;
  map_string_interface___ extraout_RBX;
  map_string_interface___ ~r0_01;
  map_string_interface___ extraout_RBX_00;
  int ~r0_02;
  bool ~r1;
  int unaff_R14;
  int aiStackY_7e0 [128];
  string in_stack_fffffffffffffc20;
  error in_stack_fffffffffffffc30;
  undefined1 in_stack_fffffffffffffc40 [400];
  undefined7 in_stack_fffffffffffffdd0;
  undefined1 uVar11;
  int in_stack_fffffffffffffdd8;
  uint16 auStack_21e [3];
  int last_len;
  uint8 *last_ptr;
  runtime_scase local_1f0;
  undefined8 local_1e0;
  int local_1d0 [54];
  code *local_20;
  undefined8 *local_18;
  code **local_10;
  
                    /* Unresolved local var: time.Ticker * ticker@[???]
                       Unresolved local var: int ticks@[???]
                       Unresolved local var: string last@[???] */
  while (aiStackY_7e0 + 0x90 <= *(int **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  time_NewTicker(1000000000,(time_Ticker *)in_RBX);
  local_20 = main___NativeServer__monitor_deferwrap1;
  local_18 = extraout_RAX;
  local_10 = &local_20;
  uVar11 = 1;
  sVar10 = 6;
  pmVar6 = n;
  piVar3 = local_1d0;
  do {
    piVar4 = piVar3;
    pmVar8 = pmVar6;
    iVar7 = (pmVar8->cfg).Role.len;
    *piVar4 = (int)(pmVar8->cfg).Role.str;
    piVar4[1] = iVar7;
    iVar7 = (pmVar8->cfg).Mode.len;
    piVar4[2] = (int)(pmVar8->cfg).Mode.str;
    piVar4[3] = iVar7;
    iVar7 = (pmVar8->cfg).Token.len;
    piVar4[4] = (int)(pmVar8->cfg).Token.str;
    piVar4[5] = iVar7;
    iVar7 = (pmVar8->cfg).Listen.Host.len;
    piVar4[6] = (int)(pmVar8->cfg).Listen.Host.str;
    piVar4[7] = iVar7;
    pmVar6 = (main_NativeServer *)&(pmVar8->cfg).Listen.Port;
    sVar10 = sVar10 + -1;
    piVar3 = piVar4 + 8;
  } while (sVar10 != 0);
  puVar1 = (pmVar8->cfg).Target.Host.str;
  piVar4[8] = *(int *)pmVar6;
  piVar4[9] = (int)puVar1;
  iVar7 = (pmVar8->cfg).Target.Port;
  piVar4[10] = (pmVar8->cfg).Target.Host.len;
  piVar4[0xb] = iVar7;
  puVar1 = (pmVar8->cfg).Cert.str;
  piVar4[0xc] = (pmVar8->cfg).PoolPort;
  piVar4[0xd] = (int)puVar1;
  sVar10 = 6;
  piVar3 = aiStackY_7e0 + 0x80;
  piVar4 = local_1d0;
  do {
    piVar9 = piVar4;
    piVar5 = piVar3;
    iVar7 = piVar9[1];
    *piVar5 = *piVar9;
    piVar5[1] = iVar7;
    iVar7 = piVar9[3];
    piVar5[2] = piVar9[2];
    piVar5[3] = iVar7;
    iVar7 = piVar9[5];
    piVar5[4] = piVar9[4];
    piVar5[5] = iVar7;
    iVar7 = piVar9[7];
    piVar5[6] = piVar9[6];
    piVar5[7] = iVar7;
    sVar10 = sVar10 + -1;
    piVar3 = piVar5 + 8;
    piVar4 = piVar9 + 8;
  } while (sVar10 != 0);
  iVar7 = piVar9[9];
  piVar5[8] = piVar9[8];
  piVar5[9] = iVar7;
  iVar7 = piVar9[0xb];
  piVar5[10] = piVar9[10];
  piVar5[0xb] = iVar7;
  iVar7 = piVar9[0xd];
  piVar5[0xc] = piVar9[0xc];
  piVar5[0xd] = iVar7;
  c.Mode.str = (uint8 *)in_stack_fffffffffffffc30.tab;
  c.Mode.len = (int)in_stack_fffffffffffffc30.data;
  c.Role = in_stack_fffffffffffffc20;
  c.Token.str = (uint8 *)in_stack_fffffffffffffc40._0_8_;
  c.Token.len = in_stack_fffffffffffffc40._8_8_;
  c.Listen.Host.str = (uint8 *)in_stack_fffffffffffffc40._16_8_;
  c.Listen.Host.len = in_stack_fffffffffffffc40._24_8_;
  c.Listen.Port = in_stack_fffffffffffffc40._32_8_;
  c.Target.Host.str = (uint8 *)in_stack_fffffffffffffc40._40_8_;
  c.Target.Host.len = in_stack_fffffffffffffc40._48_8_;
  c.Target.Port = in_stack_fffffffffffffc40._56_8_;
  c.PoolPort = in_stack_fffffffffffffc40._64_8_;
  c.Cert.str = (uint8 *)in_stack_fffffffffffffc40._72_8_;
  c.Cert.len = in_stack_fffffffffffffc40._80_8_;
  c.Key.str = (uint8 *)in_stack_fffffffffffffc40._88_8_;
  c.Key.len = in_stack_fffffffffffffc40._96_8_;
  c.Page.str = (uint8 *)in_stack_fffffffffffffc40._104_8_;
  c.Page.len = in_stack_fffffffffffffc40._112_8_;
  c.RateMbps = (float64)in_stack_fffffffffffffc40._120_8_;
  c.TCPCongestion.str = (uint8 *)in_stack_fffffffffffffc40._128_8_;
  c.TCPCongestion.len = in_stack_fffffffffffffc40._136_8_;
  c.PriorityTCPCongestion.str = (uint8 *)in_stack_fffffffffffffc40._144_8_;
  c.PriorityTCPCongestion.len = in_stack_fffffffffffffc40._152_8_;
  c.Tun.Connections = in_stack_fffffffffffffc40._160_8_;
  c.Tun.BulkCarriers = in_stack_fffffffffffffc40._168_8_;
  c.Tun.NativeTunReadBatch = (main_tunReadBatchChoice)in_stack_fffffffffffffc40[0xb0];
  c.Tun._17_7_ = in_stack_fffffffffffffc40._177_7_;
  c.Tun.PriorityQueueBytes = in_stack_fffffffffffffc40._184_8_;
  c.Tun.PriorityQueueAgeMS = in_stack_fffffffffffffc40._192_8_;
  c.Tun.AdaptiveQueueShrink = (main_queueShrinkChoice)in_stack_fffffffffffffc40[200];
  c.Tun._41_7_ = in_stack_fffffffffffffc40._201_7_;
  c.Tun.Name.str = (uint8 *)in_stack_fffffffffffffc40._208_8_;
  c.Tun.Name.len = in_stack_fffffffffffffc40._216_8_;
  c.Tun.LocalIP.str = (uint8 *)in_stack_fffffffffffffc40._224_8_;
  c.Tun.LocalIP.len = in_stack_fffffffffffffc40._232_8_;
  c.Tun.PeerIP.str = (uint8 *)in_stack_fffffffffffffc40._240_8_;
  c.Tun.PeerIP.len = in_stack_fffffffffffffc40._248_8_;
  c.Tun.MTU = in_stack_fffffffffffffc40._256_8_;
  c.Tun.BatchBytes = in_stack_fffffffffffffc40._264_8_;
  c.Tun.ShapeMbps = (float64)in_stack_fffffffffffffc40._272_8_;
  c.Tun.LocalSources.array = (string *)in_stack_fffffffffffffc40._280_8_;
  c.Tun.LocalSources.len = in_stack_fffffffffffffc40._288_8_;
  c.Tun.LocalSources.cap = in_stack_fffffffffffffc40._296_8_;
  c.Tun.PeerDestinations.array = (string *)in_stack_fffffffffffffc40._304_8_;
  c.Tun.PeerDestinations.len = in_stack_fffffffffffffc40._312_8_;
  c.Tun.PeerDestinations.cap = in_stack_fffffffffffffc40._320_8_;
  c.Tun.PeerSources.array = (string *)in_stack_fffffffffffffc40._328_8_;
  c.Tun.PeerSources.len = in_stack_fffffffffffffc40._336_8_;
  c.Tun.PeerSources.cap = in_stack_fffffffffffffc40._344_8_;
  c.Tun.LocalDestinations.array = (string *)in_stack_fffffffffffffc40._352_8_;
  c.Tun.LocalDestinations.len = in_stack_fffffffffffffc40._360_8_;
  c.Tun.LocalDestinations.cap = in_stack_fffffffffffffc40._368_8_;
  c.page.array = (uint8 *)in_stack_fffffffffffffc40._376_8_;
  c.page.len = in_stack_fffffffffffffc40._384_8_;
  c.page.cap = in_stack_fffffffffffffc40._392_8_;
  ~r0.str._7_1_ = uVar11;
  ~r0.str._0_7_ = in_stack_fffffffffffffdd0;
  ~r0.len = in_stack_fffffffffffffdd8;
  main_certificateStamp(c,~r0);
  iVar7 = 0;
  ~r0_01 = extraout_RBX;
  while( true ) {
    main___NativeServer__snapshot(n,~r0_01);
    main_writeStatus(in_stack_fffffffffffffc20,in_RBX,in_stack_fffffffffffffc30);
    local_1e0 = (*(code *)(n->ctx).tab[1].Inter)((n->ctx).data);
    local_1f0.c = (runtime_hchan *)*extraout_RAX;
    runtime_selectgo(&local_1f0,auStack_21e + -5,(uintptr *)0x0,0,2,true,~r0_02,~r1);
    if (extraout_RAX_00 != 0) break;
    if (iVar7 * -0x1111111111111111 + 0xf777777777777777U < 0x1111111111111111) {
                    /* Unresolved local var: string current@[???] */
      sVar10 = 6;
      piVar3 = local_1d0;
      pmVar6 = n;
      do {
        pmVar8 = pmVar6;
        piVar4 = piVar3;
        iVar2 = (pmVar8->cfg).Role.len;
        *piVar4 = (int)(pmVar8->cfg).Role.str;
        piVar4[1] = iVar2;
        iVar2 = (pmVar8->cfg).Mode.len;
        piVar4[2] = (int)(pmVar8->cfg).Mode.str;
        piVar4[3] = iVar2;
        iVar2 = (pmVar8->cfg).Token.len;
        piVar4[4] = (int)(pmVar8->cfg).Token.str;
        piVar4[5] = iVar2;
        iVar2 = (pmVar8->cfg).Listen.Host.len;
        piVar4[6] = (int)(pmVar8->cfg).Listen.Host.str;
        piVar4[7] = iVar2;
        pmVar6 = (main_NativeServer *)&(pmVar8->cfg).Listen.Port;
        sVar10 = sVar10 + -1;
        piVar3 = piVar4 + 8;
      } while (sVar10 != 0);
      puVar1 = (pmVar8->cfg).Target.Host.str;
      piVar4[8] = *(int *)pmVar6;
      piVar4[9] = (int)puVar1;
      iVar2 = (pmVar8->cfg).Target.Port;
      piVar4[10] = (pmVar8->cfg).Target.Host.len;
      piVar4[0xb] = iVar2;
      puVar1 = (pmVar8->cfg).Cert.str;
      piVar4[0xc] = (pmVar8->cfg).PoolPort;
      piVar4[0xd] = (int)puVar1;
      sVar10 = 6;
      piVar3 = aiStackY_7e0 + 0x80;
      piVar4 = local_1d0;
      do {
        piVar9 = piVar4;
        piVar5 = piVar3;
        iVar2 = piVar9[1];
        *piVar5 = *piVar9;
        piVar5[1] = iVar2;
        iVar2 = piVar9[3];
        piVar5[2] = piVar9[2];
        piVar5[3] = iVar2;
        iVar2 = piVar9[5];
        piVar5[4] = piVar9[4];
        piVar5[5] = iVar2;
        iVar2 = piVar9[7];
        piVar5[6] = piVar9[6];
        piVar5[7] = iVar2;
        sVar10 = sVar10 + -1;
        piVar3 = piVar5 + 8;
        piVar4 = piVar9 + 8;
      } while (sVar10 != 0);
      iVar2 = piVar9[9];
      piVar5[8] = piVar9[8];
      piVar5[9] = iVar2;
      iVar2 = piVar9[0xb];
      piVar5[10] = piVar9[10];
      piVar5[0xb] = iVar2;
      iVar2 = piVar9[0xd];
      piVar5[0xc] = piVar9[0xc];
      piVar5[0xd] = iVar2;
      c_00.Mode.str = (uint8 *)in_stack_fffffffffffffc30.tab;
      c_00.Mode.len = (int)in_stack_fffffffffffffc30.data;
      c_00.Role = in_stack_fffffffffffffc20;
      c_00.Token.str = (uint8 *)in_stack_fffffffffffffc40._0_8_;
      c_00.Token.len = in_stack_fffffffffffffc40._8_8_;
      c_00.Listen.Host.str = (uint8 *)in_stack_fffffffffffffc40._16_8_;
      c_00.Listen.Host.len = in_stack_fffffffffffffc40._24_8_;
      c_00.Listen.Port = in_stack_fffffffffffffc40._32_8_;
      c_00.Target.Host.str = (uint8 *)in_stack_fffffffffffffc40._40_8_;
      c_00.Target.Host.len = in_stack_fffffffffffffc40._48_8_;
      c_00.Target.Port = in_stack_fffffffffffffc40._56_8_;
      c_00.PoolPort = in_stack_fffffffffffffc40._64_8_;
      c_00.Cert.str = (uint8 *)in_stack_fffffffffffffc40._72_8_;
      c_00.Cert.len = in_stack_fffffffffffffc40._80_8_;
      c_00.Key.str = (uint8 *)in_stack_fffffffffffffc40._88_8_;
      c_00.Key.len = in_stack_fffffffffffffc40._96_8_;
      c_00.Page.str = (uint8 *)in_stack_fffffffffffffc40._104_8_;
      c_00.Page.len = in_stack_fffffffffffffc40._112_8_;
      c_00.RateMbps = (float64)in_stack_fffffffffffffc40._120_8_;
      c_00.TCPCongestion.str = (uint8 *)in_stack_fffffffffffffc40._128_8_;
      c_00.TCPCongestion.len = in_stack_fffffffffffffc40._136_8_;
      c_00.PriorityTCPCongestion.str = (uint8 *)in_stack_fffffffffffffc40._144_8_;
      c_00.PriorityTCPCongestion.len = in_stack_fffffffffffffc40._152_8_;
      c_00.Tun.Connections = in_stack_fffffffffffffc40._160_8_;
      c_00.Tun.BulkCarriers = in_stack_fffffffffffffc40._168_8_;
      c_00.Tun.NativeTunReadBatch = (main_tunReadBatchChoice)in_stack_fffffffffffffc40[0xb0];
      c_00.Tun._17_7_ = in_stack_fffffffffffffc40._177_7_;
      c_00.Tun.PriorityQueueBytes = in_stack_fffffffffffffc40._184_8_;
      c_00.Tun.PriorityQueueAgeMS = in_stack_fffffffffffffc40._192_8_;
      c_00.Tun.AdaptiveQueueShrink = (main_queueShrinkChoice)in_stack_fffffffffffffc40[200];
      c_00.Tun._41_7_ = in_stack_fffffffffffffc40._201_7_;
      c_00.Tun.Name.str = (uint8 *)in_stack_fffffffffffffc40._208_8_;
      c_00.Tun.Name.len = in_stack_fffffffffffffc40._216_8_;
      c_00.Tun.LocalIP.str = (uint8 *)in_stack_fffffffffffffc40._224_8_;
      c_00.Tun.LocalIP.len = in_stack_fffffffffffffc40._232_8_;
      c_00.Tun.PeerIP.str = (uint8 *)in_stack_fffffffffffffc40._240_8_;
      c_00.Tun.PeerIP.len = in_stack_fffffffffffffc40._248_8_;
      c_00.Tun.MTU = in_stack_fffffffffffffc40._256_8_;
      c_00.Tun.BatchBytes = in_stack_fffffffffffffc40._264_8_;
      c_00.Tun.ShapeMbps = (float64)in_stack_fffffffffffffc40._272_8_;
      c_00.Tun.LocalSources.array = (string *)in_stack_fffffffffffffc40._280_8_;
      c_00.Tun.LocalSources.len = in_stack_fffffffffffffc40._288_8_;
      c_00.Tun.LocalSources.cap = in_stack_fffffffffffffc40._296_8_;
      c_00.Tun.PeerDestinations.array = (string *)in_stack_fffffffffffffc40._304_8_;
      c_00.Tun.PeerDestinations.len = in_stack_fffffffffffffc40._312_8_;
      c_00.Tun.PeerDestinations.cap = in_stack_fffffffffffffc40._320_8_;
      c_00.Tun.PeerSources.array = (string *)in_stack_fffffffffffffc40._328_8_;
      c_00.Tun.PeerSources.len = in_stack_fffffffffffffc40._336_8_;
      c_00.Tun.PeerSources.cap = in_stack_fffffffffffffc40._344_8_;
      c_00.Tun.LocalDestinations.array = (string *)in_stack_fffffffffffffc40._352_8_;
      c_00.Tun.LocalDestinations.len = in_stack_fffffffffffffc40._360_8_;
      c_00.Tun.LocalDestinations.cap = in_stack_fffffffffffffc40._368_8_;
      c_00.page.array = (uint8 *)in_stack_fffffffffffffc40._376_8_;
      c_00.page.len = in_stack_fffffffffffffc40._384_8_;
      c_00.page.cap = in_stack_fffffffffffffc40._392_8_;
      ~r0_00.str._7_1_ = uVar11;
      ~r0_00.str._0_7_ = in_stack_fffffffffffffdd0;
      ~r0_00.len = in_stack_fffffffffffffdd8;
      main_certificateStamp(c_00,~r0_00);
      if (((extraout_RBX_00 != ~r0_01) || (runtime_memequal(), extraout_AL == '\0')) &&
         (main___NativeServer__loadCertificate(n,true,(error)in_stack_fffffffffffffc20),
         extraout_RAX_01 == 0)) {
        ~r0_01 = extraout_RBX_00;
      }
    }
    iVar7 = iVar7 + 1;
  }
  (**local_10)();
  return;
}

