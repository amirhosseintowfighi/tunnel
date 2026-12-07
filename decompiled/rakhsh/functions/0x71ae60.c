// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.runSessionWithIngress.func17
// address: 0x71ae60
// body: available
// range: 0x71ae60-0x71b339 inclusive
// range: 0x71b340-0x71bccf inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64528 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:472
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.runSessionWithIngress.func17() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

undefined1  [16]
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_runSessionWithIngress_func17
          (struct___F_uintptr__X0__tunnel_Config__X1_context_Context__X2_chan_tunnel_packet__X3_chan_tunnel_packet__X4__tunnel_muxPC__X5_chan_tunnel_packet__X6_uint64__X7__tunnel_Stats__X8_net_Conn__
           *_context)

{
  int *piVar1;
  int *piVar2;
  bool bVar3;
  Done *pDVar4;
  runtime_hchan *c;
  code *pcVar5;
  int iVar6;
  char *pcVar7;
  bool bVar8;
  net_Conn *pnVar9;
  char cVar10;
  undefined8 uVar11;
  void *self;
  <_chan_struct___ prVar12;
  undefined8 uVar13;
  undefined8 extraout_RAX;
  time_Duration tVar14;
  time_Timer *ptVar15;
  undefined8 extraout_RAX_00;
  undefined8 extraout_RAX_01;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  undefined8 extraout_RCX_02;
  pxcloud_next_internal_tunnel_Config *ppVar16;
  int iVar17;
  undefined1 uVar18;
  char extraout_BL;
  undefined8 uVar19;
  context_Context_itab *pcVar20;
  undefined8 extraout_RBX;
  undefined8 extraout_RBX_00;
  undefined8 extraout_RBX_01;
  undefined8 extraout_RBX_02;
  undefined1 *puVar21;
  undefined1 *unaff_RBP;
  undefined1 *puVar22;
  undefined8 extraout_RSI;
  undefined8 extraout_RDI;
  undefined8 extraout_R8;
  undefined8 extraout_R9;
  undefined1 extraout_R10B;
  byte bVar23;
  uint uVar24;
  uintptr uVar25;
  undefined8 uVar26;
  undefined1 auVar27 [16];
  any e;
  time_Time tVar28;
  time_Time t;
  time_Time t_00;
  time_Time t_01;
  time_Time t_02;
  multireturn_int_bool_ mVar29;
  multireturn_bool_bool_ mVar30;
  
  uVar25 = 0;
  uVar26 = 0;
  while( true ) {
    puVar21 = (undefined1 *)register0x00000020;
    puVar22 = unaff_RBP;
    if (CURRENT_G.stackguard0 < (undefined1 *)((int)register0x00000020 + -0x2a8)) break;
LAB_0071bcc6:
    *(undefined8 *)(puVar21 + -8) = 0x71bccb;
    runtime::runtime_morestack();
    register0x00000020 = (BADSPACEBASE *)puVar21;
    unaff_RBP = puVar22;
  }
  puVar22 = (undefined1 *)((int)register0x00000020 + -8);
  *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
  puVar21 = (undefined1 *)((int)register0x00000020 + -0x328);
  *(pxcloud_next_internal_tunnel_Stats **)((int)register0x00000020 + -0x228) = _context->X7;
  pcVar20 = (_context->X1).tab;
  *(context_Context_itab **)((int)register0x00000020 + -0x278) = pcVar20;
  self = (_context->X1).data;
  *(void **)((int)register0x00000020 + -0x1b8) = self;
  *(chan_tunnel_packet *)((int)register0x00000020 + -0x1b0) = _context->X2;
  *(chan_tunnel_packet *)((int)register0x00000020 + -0x1d0) = _context->X3;
  *(pxcloud_next_internal_tunnel_muxPC **)((int)register0x00000020 + -0x1d8) = _context->X4;
  *(net_Conn_itab **)((int)register0x00000020 + -0x288) = (_context->X8).tab;
  *(unsafe_Pointer *)((int)register0x00000020 + -0x1c0) = (_context->X8).data;
  *(chan_tunnel_packet *)((int)register0x00000020 + -0x1a8) = _context->X5;
  *(uint64 *)((int)register0x00000020 + -0x298) = _context->X6;
  ppVar16 = _context->X0;
  *(pxcloud_next_internal_tunnel_Config **)((int)register0x00000020 + -0x10) = ppVar16;
  *(undefined8 *)((int)register0x00000020 + -0x2b8) = 0;
  *(undefined1 *)((int)register0x00000020 + -0x2b0) = 0;
  uVar13 = 0;
  *(undefined8 *)((int)register0x00000020 + -0x1e0) = 0;
  *(undefined8 *)((int)register0x00000020 + -0x270) = 0;
  uVar11 = 0;
LAB_0071af88:
  *(undefined8 *)((int)register0x00000020 + -0x2a0) = uVar11;
  *(undefined8 *)((int)register0x00000020 + -0x2a8) = uVar13;
  *(uintptr *)((int)register0x00000020 + -0x220) = uVar25;
  *(undefined8 *)((int)register0x00000020 + -0x218) = uVar26;
  *(uintptr *)((int)register0x00000020 + -0x210) = uVar25;
  *(undefined8 *)((int)register0x00000020 + -0x208) = uVar26;
  *(uintptr *)((int)register0x00000020 + -0x200) = uVar25;
  *(undefined8 *)((int)register0x00000020 + -0x1f8) = uVar26;
  *(uintptr *)((int)register0x00000020 + -0x1f0) = uVar25;
  *(undefined8 *)((int)register0x00000020 + -0x1e8) = uVar26;
  if (ppVar16->TCPDatagrams == false) {
    pDVar4 = pcVar20->Done;
    *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71afcc;
    prVar12 = (*pDVar4)(self);
    *(uintptr *)((int)register0x00000020 + -0x120) = uVar25;
    *(undefined8 *)((int)register0x00000020 + -0x118) = uVar26;
    *(uintptr *)((int)register0x00000020 + -0x110) = uVar25;
    *(undefined8 *)((int)register0x00000020 + -0x108) = uVar26;
    *(uintptr *)((int)register0x00000020 + -0x100) = uVar25;
    *(undefined8 *)((int)register0x00000020 + -0xf8) = uVar26;
    *(uintptr *)((int)register0x00000020 + -0xf0) = uVar25;
    *(undefined8 *)((int)register0x00000020 + -0xe8) = uVar26;
    *(uintptr *)((int)register0x00000020 + -0x30) = uVar25;
    *(undefined8 *)((int)register0x00000020 + -0x28) = uVar26;
    *(uintptr *)((int)register0x00000020 + -0x20) = uVar25;
    *(undefined8 *)((int)register0x00000020 + -0x18) = uVar26;
    *(<_chan_struct___ *)((int)register0x00000020 + -0x20) = prVar12;
    *(undefined8 *)((int)register0x00000020 + -0x30) =
         *(undefined8 *)((int)register0x00000020 + -0x1b0);
    *(uintptr **)((int)register0x00000020 + -0x28) = (uintptr *)((int)register0x00000020 + -0x120);
    *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b036;
    mVar29 = runtime::runtime_selectgo
                       ((runtime_scase *)((int)register0x00000020 + -0x30),
                        (uint16 *)((int)register0x00000020 + -0x2c8),(uintptr *)0x0,0,2,false);
    uVar18 = mVar29.~r1;
    if (-1 < mVar29.~r0) {
      if (mVar29.~r0 != 0) {
        pcVar5 = *(code **)(*(int *)((int)register0x00000020 + -0x278) + 0x28);
        *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bbf2;
        auVar27 = (*pcVar5)(*(undefined8 *)((int)register0x00000020 + -0x1b8),uVar18);
        return auVar27;
      }
      *(undefined8 *)((int)register0x00000020 + -0x220) =
           *(undefined8 *)((int)register0x00000020 + -0x120);
      *(undefined8 *)((int)register0x00000020 + -0x218) =
           *(undefined8 *)((int)register0x00000020 + -0x118);
      *(undefined8 *)((int)register0x00000020 + -0x210) =
           *(undefined8 *)((int)register0x00000020 + -0x110);
      *(undefined8 *)((int)register0x00000020 + -0x208) =
           *(undefined8 *)((int)register0x00000020 + -0x108);
      *(undefined8 *)((int)register0x00000020 + -0x200) =
           *(undefined8 *)((int)register0x00000020 + -0x100);
      *(undefined8 *)((int)register0x00000020 + -0x1f8) =
           *(undefined8 *)((int)register0x00000020 + -0xf8);
      *(undefined8 *)((int)register0x00000020 + -0x1f0) =
           *(undefined8 *)((int)register0x00000020 + -0xf0);
      *(undefined8 *)((int)register0x00000020 + -0x1e8) =
           *(undefined8 *)((int)register0x00000020 + -0xe8);
    }
    if (*(int *)((int)register0x00000020 + -0x220) == 0) {
      iVar17 = *(int *)((int)register0x00000020 + -0x270);
      if (3 < iVar17) {
        c = *(runtime_hchan **)(*(int *)((int)register0x00000020 + -0x1d8) + 0x20);
        *(uintptr *)((int)register0x00000020 + -0x120) = uVar25;
        *(undefined8 *)((int)register0x00000020 + -0x118) = uVar26;
        *(uintptr *)((int)register0x00000020 + -0x110) = uVar25;
        *(undefined8 *)((int)register0x00000020 + -0x108) = uVar26;
        *(uintptr *)((int)register0x00000020 + -0x100) = uVar25;
        *(undefined8 *)((int)register0x00000020 + -0xf8) = uVar26;
        *(uintptr *)((int)register0x00000020 + -0xf0) = uVar25;
        *(undefined8 *)((int)register0x00000020 + -0xe8) = uVar26;
        *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b0cb;
        mVar30 = runtime::runtime_selectnbrecv((uintptr *)((int)register0x00000020 + -0x120),c);
        uVar18 = mVar30.~r1;
        if (mVar30.~r0 == false) {
          iVar17 = *(int *)((int)register0x00000020 + -0x270);
        }
        else {
          *(undefined8 *)((int)register0x00000020 + -0x220) =
               *(undefined8 *)((int)register0x00000020 + -0x120);
          *(undefined8 *)((int)register0x00000020 + -0x218) =
               *(undefined8 *)((int)register0x00000020 + -0x118);
          *(undefined8 *)((int)register0x00000020 + -0x210) =
               *(undefined8 *)((int)register0x00000020 + -0x110);
          *(undefined8 *)((int)register0x00000020 + -0x208) =
               *(undefined8 *)((int)register0x00000020 + -0x108);
          *(undefined8 *)((int)register0x00000020 + -0x200) =
               *(undefined8 *)((int)register0x00000020 + -0x100);
          *(undefined8 *)((int)register0x00000020 + -0x1f8) =
               *(undefined8 *)((int)register0x00000020 + -0xf8);
          *(undefined8 *)((int)register0x00000020 + -0x1f0) =
               *(undefined8 *)((int)register0x00000020 + -0xf0);
          *(undefined8 *)((int)register0x00000020 + -0x1e8) =
               *(undefined8 *)((int)register0x00000020 + -0xe8);
          iVar17 = 0;
        }
      }
    }
    else {
      iVar17 = *(int *)((int)register0x00000020 + -0x270);
    }
    if (*(int *)((int)register0x00000020 + -0x220) == 0) {
      *(int *)((int)register0x00000020 + -0x240) = iVar17;
      *(uintptr *)((int)register0x00000020 + -0x120) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x118) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x110) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x108) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x100) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0xf8) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0xf0) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0xe8) = uVar26;
      *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b14f;
      mVar30 = runtime::runtime_selectnbrecv
                         ((uintptr *)((int)register0x00000020 + -0x120),
                          *(runtime_hchan **)((int)register0x00000020 + -0x1d0));
      uVar18 = mVar30.~r1;
      if (mVar30.~r0 == false) {
        iVar17 = *(int *)((int)register0x00000020 + -0x240);
      }
      else {
        *(undefined8 *)((int)register0x00000020 + -0x220) =
             *(undefined8 *)((int)register0x00000020 + -0x120);
        *(undefined8 *)((int)register0x00000020 + -0x218) =
             *(undefined8 *)((int)register0x00000020 + -0x118);
        *(undefined8 *)((int)register0x00000020 + -0x210) =
             *(undefined8 *)((int)register0x00000020 + -0x110);
        *(undefined8 *)((int)register0x00000020 + -0x208) =
             *(undefined8 *)((int)register0x00000020 + -0x108);
        *(undefined8 *)((int)register0x00000020 + -0x200) =
             *(undefined8 *)((int)register0x00000020 + -0x100);
        *(undefined8 *)((int)register0x00000020 + -0x1f8) =
             *(undefined8 *)((int)register0x00000020 + -0xf8);
        *(undefined8 *)((int)register0x00000020 + -0x1f0) =
             *(undefined8 *)((int)register0x00000020 + -0xf0);
        *(undefined8 *)((int)register0x00000020 + -0x1e8) =
             *(undefined8 *)((int)register0x00000020 + -0xe8);
        iVar17 = *(int *)((int)register0x00000020 + -0x240) + 1;
      }
    }
    if (*(int *)((int)register0x00000020 + -0x220) == 0) {
      *(int *)((int)register0x00000020 + -0x248) = iVar17;
      pcVar5 = *(code **)(*(int *)((int)register0x00000020 + -0x278) + 0x20);
      *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b1cb;
      uVar13 = (*pcVar5)(*(undefined8 *)((int)register0x00000020 + -0x1b8),uVar18);
      *(uintptr *)((int)register0x00000020 + -0x120) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x118) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x110) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x108) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x100) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0xf8) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0xf0) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0xe8) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x160) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x158) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x150) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x148) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x140) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x138) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x130) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x128) = uVar26;
      uVar11 = *(undefined8 *)(*(int *)((int)register0x00000020 + -0x1d8) + 0x20);
      *(uintptr *)((int)register0x00000020 + -0x1a0) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x198) = uVar26;
      *(uintptr *)((int)register0x00000020 + -400) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x188) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x180) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x178) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x170) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x168) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x70) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x68) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x60) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x58) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x50) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x48) = uVar26;
      *(uintptr *)((int)register0x00000020 + -0x40) = uVar25;
      *(undefined8 *)((int)register0x00000020 + -0x38) = uVar26;
      *(undefined8 *)((int)register0x00000020 + -0x40) = uVar13;
      *(undefined8 *)((int)register0x00000020 + -0x50) =
           *(undefined8 *)((int)register0x00000020 + -0x1b0);
      *(uintptr **)((int)register0x00000020 + -0x48) = (uintptr *)((int)register0x00000020 + -0x120)
      ;
      *(undefined8 *)((int)register0x00000020 + -0x60) =
           *(undefined8 *)((int)register0x00000020 + -0x1d0);
      *(uintptr **)((int)register0x00000020 + -0x58) = (uintptr *)((int)register0x00000020 + -0x160)
      ;
      *(undefined8 *)((int)register0x00000020 + -0x70) = uVar11;
      *(uintptr **)((int)register0x00000020 + -0x68) = (uintptr *)((int)register0x00000020 + -0x1a0)
      ;
      *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b2ac;
      mVar29 = runtime::runtime_selectgo
                         ((runtime_scase *)((int)register0x00000020 + -0x70),
                          (uint16 *)((int)register0x00000020 + -0x2d8),(uintptr *)0x0,0,4,true);
      iVar17 = mVar29.~r0;
      if (iVar17 == 0) {
        *(undefined8 *)((int)register0x00000020 + -0x220) =
             *(undefined8 *)((int)register0x00000020 + -0x1a0);
        *(undefined8 *)((int)register0x00000020 + -0x218) =
             *(undefined8 *)((int)register0x00000020 + -0x198);
        *(undefined8 *)((int)register0x00000020 + -0x210) =
             *(undefined8 *)((int)register0x00000020 + -400);
        *(undefined8 *)((int)register0x00000020 + -0x208) =
             *(undefined8 *)((int)register0x00000020 + -0x188);
        *(undefined8 *)((int)register0x00000020 + -0x200) =
             *(undefined8 *)((int)register0x00000020 + -0x180);
        *(undefined8 *)((int)register0x00000020 + -0x1f8) =
             *(undefined8 *)((int)register0x00000020 + -0x178);
        *(undefined8 *)((int)register0x00000020 + -0x1f0) =
             *(undefined8 *)((int)register0x00000020 + -0x170);
        *(undefined8 *)((int)register0x00000020 + -0x1e8) =
             *(undefined8 *)((int)register0x00000020 + -0x168);
        iVar17 = 0;
      }
      else if (iVar17 == 1) {
        *(undefined8 *)((int)register0x00000020 + -0x220) =
             *(undefined8 *)((int)register0x00000020 + -0x160);
        *(undefined8 *)((int)register0x00000020 + -0x218) =
             *(undefined8 *)((int)register0x00000020 + -0x158);
        *(undefined8 *)((int)register0x00000020 + -0x210) =
             *(undefined8 *)((int)register0x00000020 + -0x150);
        *(undefined8 *)((int)register0x00000020 + -0x208) =
             *(undefined8 *)((int)register0x00000020 + -0x148);
        *(undefined8 *)((int)register0x00000020 + -0x200) =
             *(undefined8 *)((int)register0x00000020 + -0x140);
        *(undefined8 *)((int)register0x00000020 + -0x1f8) =
             *(undefined8 *)((int)register0x00000020 + -0x138);
        *(undefined8 *)((int)register0x00000020 + -0x1f0) =
             *(undefined8 *)((int)register0x00000020 + -0x130);
        *(undefined8 *)((int)register0x00000020 + -0x1e8) =
             *(undefined8 *)((int)register0x00000020 + -0x128);
        iVar17 = *(int *)((int)register0x00000020 + -0x248) + 1;
      }
      else {
        if (iVar17 != 2) {
          pcVar5 = *(code **)(*(int *)((int)register0x00000020 + -0x278) + 0x28);
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bbd3;
          auVar27 = (*pcVar5)(*(undefined8 *)((int)register0x00000020 + -0x1b8),mVar29.~r1);
          return auVar27;
        }
        *(undefined8 *)((int)register0x00000020 + -0x220) =
             *(undefined8 *)((int)register0x00000020 + -0x120);
        *(undefined8 *)((int)register0x00000020 + -0x218) =
             *(undefined8 *)((int)register0x00000020 + -0x118);
        *(undefined8 *)((int)register0x00000020 + -0x210) =
             *(undefined8 *)((int)register0x00000020 + -0x110);
        *(undefined8 *)((int)register0x00000020 + -0x208) =
             *(undefined8 *)((int)register0x00000020 + -0x108);
        *(undefined8 *)((int)register0x00000020 + -0x200) =
             *(undefined8 *)((int)register0x00000020 + -0x100);
        *(undefined8 *)((int)register0x00000020 + -0x1f8) =
             *(undefined8 *)((int)register0x00000020 + -0xf8);
        *(undefined8 *)((int)register0x00000020 + -0x1f0) =
             *(undefined8 *)((int)register0x00000020 + -0xf0);
        *(undefined8 *)((int)register0x00000020 + -0x1e8) =
             *(undefined8 *)((int)register0x00000020 + -0xe8);
        iVar17 = *(int *)((int)register0x00000020 + -0x248);
      }
    }
  }
  else {
    *(uintptr *)((int)register0x00000020 + -0x120) = uVar25;
    *(undefined8 *)((int)register0x00000020 + -0x118) = uVar26;
    *(uintptr *)((int)register0x00000020 + -0x110) = uVar25;
    *(undefined8 *)((int)register0x00000020 + -0x108) = uVar26;
    *(uintptr *)((int)register0x00000020 + -0x100) = uVar25;
    *(undefined8 *)((int)register0x00000020 + -0xf8) = uVar26;
    *(uintptr *)((int)register0x00000020 + -0xf0) = uVar25;
    *(undefined8 *)((int)register0x00000020 + -0xe8) = uVar26;
    *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b3b9;
    pxcloud_next_internal_tunnel___packetScheduler__next
              ((pxcloud_next_internal_tunnel_packetScheduler *)((int)register0x00000020 + -0x2b8));
    *(undefined8 *)((int)register0x00000020 + -0xd0) = extraout_RAX;
    *(undefined8 *)((int)register0x00000020 + -200) = extraout_RBX;
    *(undefined8 *)((int)register0x00000020 + -0xc0) = extraout_RCX;
    *(undefined8 *)((int)register0x00000020 + -0xb8) = extraout_RDI;
    *(undefined8 *)((int)register0x00000020 + -0xb0) = extraout_RSI;
    *(undefined8 *)((int)register0x00000020 + -0xa8) = extraout_R8;
    *(undefined8 *)((int)register0x00000020 + -0xa0) = extraout_R9;
    *(undefined1 *)((int)register0x00000020 + -0x98) = extraout_R10B;
    *(undefined8 *)((int)register0x00000020 + -0x120) =
         *(undefined8 *)((int)register0x00000020 + -0xd0);
    *(undefined8 *)((int)register0x00000020 + -0x118) =
         *(undefined8 *)((int)register0x00000020 + -200);
    *(undefined8 *)((int)register0x00000020 + -0x110) =
         *(undefined8 *)((int)register0x00000020 + -0xc0);
    *(undefined8 *)((int)register0x00000020 + -0x108) =
         *(undefined8 *)((int)register0x00000020 + -0xb8);
    *(undefined8 *)((int)register0x00000020 + -0x100) =
         *(undefined8 *)((int)register0x00000020 + -0xb0);
    *(undefined8 *)((int)register0x00000020 + -0xf8) =
         *(undefined8 *)((int)register0x00000020 + -0xa8);
    *(undefined8 *)((int)register0x00000020 + -0xf0) =
         *(undefined8 *)((int)register0x00000020 + -0xa0);
    *(undefined8 *)((int)register0x00000020 + -0xe8) =
         *(undefined8 *)((int)register0x00000020 + -0x98);
    *(undefined8 *)((int)register0x00000020 + -0x220) =
         *(undefined8 *)((int)register0x00000020 + -0xd0);
    *(undefined8 *)((int)register0x00000020 + -0x218) =
         *(undefined8 *)((int)register0x00000020 + -200);
    *(undefined8 *)((int)register0x00000020 + -0x210) =
         *(undefined8 *)((int)register0x00000020 + -0xc0);
    *(undefined8 *)((int)register0x00000020 + -0x208) =
         *(undefined8 *)((int)register0x00000020 + -0xb8);
    *(undefined8 *)((int)register0x00000020 + -0x200) =
         *(undefined8 *)((int)register0x00000020 + -0xb0);
    *(undefined8 *)((int)register0x00000020 + -0x1f8) =
         *(undefined8 *)((int)register0x00000020 + -0xa8);
    *(undefined8 *)((int)register0x00000020 + -0x1f0) =
         *(undefined8 *)((int)register0x00000020 + -0xa0);
    *(undefined8 *)((int)register0x00000020 + -0x1e8) =
         *(undefined8 *)((int)register0x00000020 + -0x98);
    if (*(int *)((int)register0x00000020 + -0x328) != 0) {
      return *(undefined1 (*) [16])((int)register0x00000020 + -0x328);
    }
    iVar17 = *(int *)((int)register0x00000020 + -0x270);
  }
  *(int *)((int)register0x00000020 + -0x270) = iVar17;
  if (*(char *)((int)register0x00000020 + -0x1e8) == '\x02') {
    if (*(int *)((int)register0x00000020 + -0x1f0) == *(int *)((int)register0x00000020 + -0x298)) {
      if (*(int *)((int)register0x00000020 + -0x218) < 2) {
        ppVar16 = *(pxcloud_next_internal_tunnel_Config **)((int)register0x00000020 + -0x10);
      }
      else if (**(char **)((int)register0x00000020 + -0x220) == '\x02') {
        iVar17 = *(int *)((int)register0x00000020 + -0x218) + -1;
        ppVar16 = *(pxcloud_next_internal_tunnel_Config **)((int)register0x00000020 + -0x10);
        if (iVar17 <= ppVar16->MTU) {
          pcVar7 = (ppVar16->Profile).str;
          iVar6 = (ppVar16->Profile).len;
          bVar3 = ppVar16->TCPDatagrams;
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b592;
          cVar10 = pxcloud_next_internal_tunnel_classifyLane
                             (*(char **)((int)register0x00000020 + -0x220) + 1,iVar17,
                              *(int *)((int)register0x00000020 + -0x210) + -1,pcVar7,iVar6,bVar3);
          if ((extraout_BL != '\0') && (cVar10 == '\x02')) goto LAB_0071b5ee;
          LOCK();
          *(int *)(*(int *)((int)register0x00000020 + -0x228) + 0x2e0) =
               *(int *)(*(int *)((int)register0x00000020 + -0x228) + 0x2e0) + 1;
          UNLOCK();
          ppVar16 = *(pxcloud_next_internal_tunnel_Config **)((int)register0x00000020 + -0x10);
          uVar11 = *(undefined8 *)((int)register0x00000020 + -0x2a0);
          uVar13 = *(undefined8 *)((int)register0x00000020 + -0x2a8);
          uVar19 = *(undefined8 *)((int)register0x00000020 + -0x1e0);
          goto LAB_0071af2c;
        }
      }
      else {
        ppVar16 = *(pxcloud_next_internal_tunnel_Config **)((int)register0x00000020 + -0x10);
      }
      LOCK();
      *(int *)(*(int *)((int)register0x00000020 + -0x228) + 0x2e0) =
           *(int *)(*(int *)((int)register0x00000020 + -0x228) + 0x2e0) + 1;
      UNLOCK();
      uVar11 = *(undefined8 *)((int)register0x00000020 + -0x2a0);
      uVar13 = *(undefined8 *)((int)register0x00000020 + -0x2a8);
      uVar19 = *(undefined8 *)((int)register0x00000020 + -0x1e0);
    }
    else {
      iVar6 = *(int *)((int)register0x00000020 + -0x228);
      LOCK();
      iVar17 = iVar6 + 0x2d0;
      *(int *)iVar17 = *(int *)iVar17 + 1;
      UNLOCK();
      LOCK();
      iVar6 = iVar6 + 0x18;
      *(int *)iVar6 = *(int *)iVar6 + 1;
      UNLOCK();
      ppVar16 = *(pxcloud_next_internal_tunnel_Config **)((int)register0x00000020 + -0x10);
      uVar11 = *(undefined8 *)((int)register0x00000020 + -0x2a0);
      uVar13 = *(undefined8 *)((int)register0x00000020 + -0x2a8);
      uVar19 = *(undefined8 *)((int)register0x00000020 + -0x1e0);
    }
    goto LAB_0071af2c;
  }
LAB_0071b5ee:
  *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b60b;
  tVar14 = time::time_Since(*(time_Time *)((int)register0x00000020 + -0x208));
  bVar23 = *(byte *)((int)register0x00000020 + -0x1e8);
  _context = (struct___F_uintptr__X0__tunnel_Config__X1_context_Context__X2_chan_tunnel_packet__X3_chan_tunnel_packet__X4__tunnel_muxPC__X5_chan_tunnel_packet__X6_uint64__X7__tunnel_Stats__X8_net_Conn__
              *)(uint)bVar23;
  if (bVar23 == 2) {
    if (tVar14 < 0xbebc201) goto LAB_0071b662;
  }
  else {
    if (*(int *)((int)register0x00000020 + -0x218) == 0) goto code_r0x0071bcc0;
    if ((**(char **)((int)register0x00000020 + -0x220) != '\x02') || (tVar14 < 0x2faf081)) {
LAB_0071b662:
      if (*(int *)((int)register0x00000020 + -0x218) == 0) goto LAB_0071bcba;
      if ((**(char **)((int)register0x00000020 + -0x220) != '\x01') || (tVar14 < 0xee6b281)) {
        *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b785;
        tVar28.loc = *(time_Location **)((int)register0x00000020 + -0x1e0);
        tVar28._0_16_ = *(undefined1 (*) [16])((int)register0x00000020 + -0x2a8);
        tVar14 = time::time_Until(tVar28);
        if (0 < tVar14) {
          *(time_Duration *)((int)register0x00000020 + -0x280) = tVar14;
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b79b;
          tVar28 = time::time_Now();
          *(uint64 *)((int)register0x00000020 + -0x250) = tVar28.wall;
          *(int64 *)((int)register0x00000020 + -600) = tVar28.ext;
          *(time_Location **)((int)register0x00000020 + -0xd8) = tVar28.loc;
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b7c5;
          ptVar15 = time::time_NewTimer(*(time_Duration *)((int)register0x00000020 + -0x280));
          *(time_Timer **)((int)register0x00000020 + -0x230) = ptVar15;
          pcVar5 = *(code **)(*(int *)((int)register0x00000020 + -0x278) + 0x20);
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b7e6;
          uVar13 = (*pcVar5)(*(undefined8 *)((int)register0x00000020 + -0x1b8));
          uVar11 = **(undefined8 **)((int)register0x00000020 + -0x230);
          _context = (struct___F_uintptr__X0__tunnel_Config__X1_context_Context__X2_chan_tunnel_packet__X3_chan_tunnel_packet__X4__tunnel_muxPC__X5_chan_tunnel_packet__X6_uint64__X7__tunnel_Stats__X8_net_Conn__
                      *)((int)register0x00000020 + -0x90);
          _context->F = uVar25;
          *(undefined8 *)((int)register0x00000020 + -0x88) = uVar26;
          *(uintptr *)((int)register0x00000020 + -0x80) = uVar25;
          *(undefined8 *)((int)register0x00000020 + -0x78) = uVar26;
          *(undefined8 *)((int)register0x00000020 + -0x80) = uVar13;
          *(undefined8 *)((int)register0x00000020 + -0x90) = uVar11;
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b833;
          mVar29 = runtime::runtime_selectgo
                             ((runtime_scase *)((int)register0x00000020 + -0x90),
                              (uint16 *)((int)register0x00000020 + -0x2e0),(uintptr *)0x0,0,2,true);
          if (mVar29.~r0 != 0) {
            if ((*(time_Timer **)((int)register0x00000020 + -0x230))->initTimer != false) {
              *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bc25;
              time::time_stopTimer(*(time_Timer **)((int)register0x00000020 + -0x230));
              *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bc45;
              t_02.ext = *(undefined8 *)((int)register0x00000020 + -600);
              t_02.wall = *(undefined8 *)((int)register0x00000020 + -0x250);
              t_02.loc = *(time_Location **)((int)register0x00000020 + -0xd8);
              time::time_Since(t_02);
              *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bc65;
              pxcloud_next_internal_tunnel___Stats__recordPacerWait
                        (*(pxcloud_next_internal_tunnel_Stats **)((int)register0x00000020 + -0x228))
              ;
              pcVar5 = *(code **)(*(int *)((int)register0x00000020 + -0x278) + 0x28);
              *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bc7b;
              auVar27 = (*pcVar5)(*(undefined8 *)((int)register0x00000020 + -0x1b8));
              return auVar27;
            }
            *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bca6;
            e.data = &gostr_time__Stop_called_on_uninitializ;
            e.tab = (interface____itab *)&string___String_type;
            runtime::runtime_gopanic(e);
LAB_0071bca6:
            *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bcab;
            runtime::runtime_panicBounds();
LAB_0071bcab:
            *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bcb0;
            runtime::runtime_panicBounds();
LAB_0071bcb0:
            *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bcb5;
            runtime::runtime_panicBounds();
LAB_0071bcb5:
            *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bcba;
            runtime::runtime_panicBounds();
LAB_0071bcba:
            *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bcbf;
            runtime::runtime_panicBounds();
code_r0x0071bcc0:
            *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71bcc5;
            runtime::runtime_panicBounds();
            goto LAB_0071bcc6;
          }
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b859;
          t.ext = *(undefined8 *)((int)register0x00000020 + -600);
          t.wall = *(undefined8 *)((int)register0x00000020 + -0x250);
          t.loc = *(time_Location **)((int)register0x00000020 + -0xd8);
          time::time_Since(t);
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b873;
          pxcloud_next_internal_tunnel___Stats__recordPacerWait
                    (*(pxcloud_next_internal_tunnel_Stats **)((int)register0x00000020 + -0x228));
        }
        if (*(char *)((int)register0x00000020 + -0x1e8) == '\x02') {
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b89f;
          tVar14 = time::time_Since(*(time_Time *)((int)register0x00000020 + -0x208));
          bVar8 = 200000000 < tVar14;
        }
        else {
          bVar8 = false;
        }
        if (!bVar8) {
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b912;
          tVar28 = time::time_Now();
          uVar11 = *(undefined8 *)(*(int *)((int)register0x00000020 + -0x10) + 0xb8);
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b94a;
          pxcloud_next_internal_tunnel_nextPacedSend
                    (tVar28.wall,tVar28.ext,tVar28.loc,
                     *(undefined8 *)((int)register0x00000020 + -0x2a8),
                     *(undefined8 *)((int)register0x00000020 + -0x2a0),
                     *(undefined8 *)((int)register0x00000020 + -0x1e0),
                     *(int *)((int)register0x00000020 + -0x218) + 0x50,uVar11);
          *(undefined8 *)((int)register0x00000020 + -0x250) = extraout_RAX_00;
          *(undefined8 *)((int)register0x00000020 + -600) = extraout_RBX_00;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = extraout_RCX_00;
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b967;
          tVar28 = time::time_Now();
          *(uint64 *)((int)register0x00000020 + -0x260) = tVar28.wall;
          *(int64 *)((int)register0x00000020 + -0x268) = tVar28.ext;
          *(time_Location **)((int)register0x00000020 + -0xe0) = tVar28.loc;
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b989;
          time::time_Time_Add(tVar28);
          pcVar5 = *(code **)(*(int *)((int)register0x00000020 + -0x288) + 0x48);
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b9a8;
          auVar27 = (*pcVar5)(*(undefined8 *)((int)register0x00000020 + -0x1c0),extraout_RAX_01,
                              extraout_RBX_01,extraout_RCX_01);
          *(int *)((int)register0x00000020 + -0x290) = auVar27._0_8_;
          *(int *)((int)register0x00000020 + -0x1c8) = auVar27._8_8_;
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71b9d5;
          t_00.ext = *(undefined8 *)((int)register0x00000020 + -0x268);
          t_00.wall = *(undefined8 *)((int)register0x00000020 + -0x260);
          t_00.loc = *(time_Location **)((int)register0x00000020 + -0xe0);
          time::time_Since(t_00);
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71ba05;
          pxcloud_next_internal_tunnel___operationTiming__record
                    ((pxcloud_next_internal_tunnel_operationTiming *)
                     (*(int *)((int)register0x00000020 + -0x228) + 600));
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71ba0a;
          tVar28 = time::time_Now();
          *(uint64 *)((int)register0x00000020 + -0x260) = tVar28.wall;
          *(int64 *)((int)register0x00000020 + -0x268) = tVar28.ext;
          *(time_Location **)((int)register0x00000020 + -0xe0) = tVar28.loc;
          pcVar5 = *(code **)(*(int *)((int)register0x00000020 + -0x288) + 0x50);
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71ba53;
          (*pcVar5)(*(undefined8 *)((int)register0x00000020 + -0x1c0),
                    *(undefined8 *)((int)register0x00000020 + -0x220),
                    *(undefined8 *)((int)register0x00000020 + -0x218),
                    *(undefined8 *)((int)register0x00000020 + -0x210));
          *(undefined8 *)((int)register0x00000020 + -0x2c0) = extraout_RBX_02;
          *(undefined8 *)((int)register0x00000020 + -0x238) = extraout_RCX_02;
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71ba7d;
          t_01.ext = *(undefined8 *)((int)register0x00000020 + -0x268);
          t_01.wall = *(undefined8 *)((int)register0x00000020 + -0x260);
          t_01.loc = *(time_Location **)((int)register0x00000020 + -0xe0);
          time::time_Since(t_01);
          *(undefined8 *)((int)register0x00000020 + -0x330) = 0x71baa5;
          pxcloud_next_internal_tunnel___operationTiming__record
                    ((pxcloud_next_internal_tunnel_operationTiming *)
                     (*(int *)((int)register0x00000020 + -0x228) + 0x280));
          if (*(int *)((int)register0x00000020 + -0x2c0) != 0) {
            auVar27._8_8_ = *(undefined8 *)((int)register0x00000020 + -0x238);
            auVar27._0_8_ = *(int *)((int)register0x00000020 + -0x2c0);
            return auVar27;
          }
          iVar17 = *(int *)((int)register0x00000020 + -0x228);
          LOCK();
          *(int *)(iVar17 + 0x2a8) =
               *(int *)(iVar17 + 0x2a8) + *(int *)((int)register0x00000020 + -0x218) + 0x50;
          UNLOCK();
          _context = *(struct___F_uintptr__X0__tunnel_Config__X1_context_Context__X2_chan_tunnel_packet__X3_chan_tunnel_packet__X4__tunnel_muxPC__X5_chan_tunnel_packet__X6_uint64__X7__tunnel_Stats__X8_net_Conn__
                       **)((int)register0x00000020 + -0x218);
          if (_context ==
              (struct___F_uintptr__X0__tunnel_Config__X1_context_Context__X2_chan_tunnel_packet__X3_chan_tunnel_packet__X4__tunnel_muxPC__X5_chan_tunnel_packet__X6_uint64__X7__tunnel_Stats__X8_net_Conn__
               *)0x0) goto LAB_0071bcb0;
          bVar23 = **(byte **)((int)register0x00000020 + -0x220);
          if (bVar23 == 4) {
            bVar23 = 3;
          }
          uVar24 = (uint)bVar23;
          if (3 < uVar24) goto LAB_0071bcab;
          piVar2 = (int *)(iVar17 + uVar24 * 8 + 0x218);
          piVar1 = (int *)(iVar17 + uVar24 * 8 + 0x238);
          LOCK();
          *piVar2 = *piVar2 + 1;
          UNLOCK();
          LOCK();
          pnVar9 = &_context->X8;
          _context = (struct___F_uintptr__X0__tunnel_Config__X1_context_Context__X2_chan_tunnel_packet__X3_chan_tunnel_packet__X4__tunnel_muxPC__X5_chan_tunnel_packet__X6_uint64__X7__tunnel_Stats__X8_net_Conn__
                      *)*piVar1;
          *piVar1 = (int)&pnVar9->tab + *piVar1;
          UNLOCK();
          if (*(int *)((int)register0x00000020 + -0x218) != 0) {
            if (**(char **)((int)register0x00000020 + -0x220) == '\x02') {
              LOCK();
              *(int *)(iVar17 + 0x2b8) = *(int *)(iVar17 + 0x2b8) + 1;
              UNLOCK();
              if (*(char *)((int)register0x00000020 + -0x1e8) == '\x02') {
                LOCK();
                *(int *)(iVar17 + 0x2c0) = *(int *)(iVar17 + 0x2c0) + 1;
                UNLOCK();
              }
            }
            ppVar16 = *(pxcloud_next_internal_tunnel_Config **)((int)register0x00000020 + -0x10);
            uVar11 = *(undefined8 *)((int)register0x00000020 + -600);
            uVar13 = *(undefined8 *)((int)register0x00000020 + -0x250);
            uVar19 = *(undefined8 *)((int)register0x00000020 + -0xd8);
            goto LAB_0071af2c;
          }
          goto LAB_0071bca6;
        }
        iVar17 = *(int *)((int)register0x00000020 + -0x228);
        LOCK();
        piVar1 = (int *)(iVar17 + 0x2d0);
        *piVar1 = *piVar1 + 1;
        UNLOCK();
        LOCK();
        piVar1 = (int *)(iVar17 + 0x78);
        *piVar1 = *piVar1 + 1;
        UNLOCK();
        ppVar16 = *(pxcloud_next_internal_tunnel_Config **)((int)register0x00000020 + -0x10);
        uVar11 = *(undefined8 *)((int)register0x00000020 + -0x2a0);
        uVar13 = *(undefined8 *)((int)register0x00000020 + -0x2a8);
        uVar19 = *(undefined8 *)((int)register0x00000020 + -0x1e0);
        goto LAB_0071af2c;
      }
    }
  }
  if (bVar23 == 2) {
    iVar17 = *(int *)((int)register0x00000020 + -0x228);
    LOCK();
    piVar1 = (int *)(iVar17 + 0x2d0);
    *piVar1 = *piVar1 + 1;
    UNLOCK();
    LOCK();
    piVar1 = (int *)(iVar17 + 0x78);
    *piVar1 = *piVar1 + 1;
    UNLOCK();
  }
  else {
    if (*(int *)((int)register0x00000020 + -0x218) == 0) goto LAB_0071bcb5;
    if (**(char **)((int)register0x00000020 + -0x220) == '\x02') {
      iVar17 = *(int *)((int)register0x00000020 + -0x228);
      LOCK();
      piVar1 = (int *)(iVar17 + 0x2d0);
      *piVar1 = *piVar1 + 1;
      UNLOCK();
      LOCK();
      piVar1 = (int *)(iVar17 + 0x60);
      *piVar1 = *piVar1 + 1;
      UNLOCK();
    }
    else {
      iVar17 = *(int *)((int)register0x00000020 + -0x228);
      LOCK();
      piVar1 = (int *)(iVar17 + 0x2d0);
      *piVar1 = *piVar1 + 1;
      UNLOCK();
      LOCK();
      piVar1 = (int *)(iVar17 + 0x68);
      *piVar1 = *piVar1 + 1;
      UNLOCK();
    }
  }
  ppVar16 = *(pxcloud_next_internal_tunnel_Config **)((int)register0x00000020 + -0x10);
  uVar11 = *(undefined8 *)((int)register0x00000020 + -0x2a0);
  uVar13 = *(undefined8 *)((int)register0x00000020 + -0x2a8);
  uVar19 = *(undefined8 *)((int)register0x00000020 + -0x1e0);
LAB_0071af2c:
  *(undefined8 *)((int)register0x00000020 + -0x1e0) = uVar19;
  pcVar20 = *(context_Context_itab **)((int)register0x00000020 + -0x278);
  self = *(void **)((int)register0x00000020 + -0x1b8);
  goto LAB_0071af88;
}

