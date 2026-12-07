// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.runSessionWithIngress.func14
// address: 0x71c1e0
// body: available
// range: 0x71c1e0-0x71c85b inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64660 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:396
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.runSessionWithIngress.func14() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

undefined1  [16]
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_runSessionWithIngress_func14
          (struct___F_uintptr__X0_net_Conn__X1__tunnel_Stats__X2__tunnel_muxPC__X3__tunnel_Config__X4__tunnel_receiveQueue__X5_chan_tunnel_packet__
           *_context)

{
  int *piVar1;
  byte bVar2;
  code *pcVar3;
  byte *pbVar4;
  runtime_hchan *prVar5;
  undefined1 uVar6;
  bool bVar7;
  dword dVar8;
  undefined8 extraout_RAX;
  int newLen;
  uint uVar9;
  int iVar10;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  int iVar11;
  int extraout_RCX_01;
  uint uVar12;
  char extraout_BL;
  undefined8 extraout_RBX;
  int extraout_RBX_00;
  uint extraout_RBX_01;
  undefined1 *puVar13;
  undefined1 *unaff_RBP;
  undefined1 *puVar14;
  bool bVar15;
  undefined8 uVar16;
  undefined8 uVar17;
  undefined1 auVar18 [16];
  __uint8 _Var19;
  time_Time tVar20;
  
  uVar16 = 0;
  uVar17 = 0;
  do {
    puVar13 = (undefined1 *)register0x00000020;
    puVar14 = unaff_RBP;
    if (CURRENT_G.stackguard0 < (undefined1 *)((int)register0x00000020 + -0xc0)) {
      puVar14 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(pxcloud_next_internal_tunnel_Config **)((int)register0x00000020 + -0x10) = _context->X3;
      *(pxcloud_next_internal_tunnel_muxPC **)((int)register0x00000020 + -0x98) = _context->X2;
      *(pxcloud_next_internal_tunnel_receiveQueue **)((int)register0x00000020 + -0xa0) =
           _context->X4;
      *(chan_tunnel_packet *)((int)register0x00000020 + -0x88) = _context->X5;
      *(net_Conn_itab **)((int)register0x00000020 + -0xd8) = (_context->X0).tab;
      *(pxcloud_next_internal_tunnel_Stats **)((int)register0x00000020 + -0xa8) = _context->X1;
      *(unsafe_Pointer *)((int)register0x00000020 + -0x90) = (_context->X0).data;
      *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c265;
      _Var19 = runtime::runtime_makeslice(&uint8___Uint8_type,0x489,0x489);
      puVar13 = (undefined1 *)((int)register0x00000020 + -0x140);
      *(uint8 **)((int)register0x00000020 + -0x18) = _Var19.array;
LAB_0071c26d:
      while( true ) {
        *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c272;
        tVar20 = time::time_Now();
        *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c285;
        time::time_Time_Add(tVar20);
        pcVar3 = *(code **)(*(int *)((int)register0x00000020 + -0xd8) + 0x40);
        *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c2a2;
        (*pcVar3)(*(undefined8 *)((int)register0x00000020 + -0x90),extraout_RAX,extraout_RBX,
                  extraout_RCX);
        pcVar3 = *(code **)(*(int *)((int)register0x00000020 + -0xd8) + 0x28);
        *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c2c8;
        (*pcVar3)(*(undefined8 *)((int)register0x00000020 + -0x90),
                  *(undefined8 *)((int)register0x00000020 + -0x18),0x489,0x489);
        if (extraout_RBX_00 != 0) {
          auVar18._8_8_ = extraout_RCX_00;
          auVar18._0_8_ = extraout_RBX_00;
          return auVar18;
        }
        if (newLen - 1U < 0x488) break;
        LOCK();
        *(int *)(*(int *)((int)register0x00000020 + -0xa8) + 0x2e0) =
             *(int *)(*(int *)((int)register0x00000020 + -0xa8) + 0x2e0) + 1;
        UNLOCK();
      }
      *(int *)((int)register0x00000020 + -0xe0) = newLen;
      LOCK();
      *(int *)(*(int *)((int)register0x00000020 + -0xa8) + 0x2b0) =
           *(int *)(*(int *)((int)register0x00000020 + -0xa8) + 0x2b0) + newLen + 0x41;
      UNLOCK();
      *(undefined8 *)((int)register0x00000020 + -0x38) =
           *(undefined8 *)((int)register0x00000020 + -0x18);
      *(int *)((int)register0x00000020 + -0x30) = newLen;
      *(undefined8 *)((int)register0x00000020 + -0x28) = 0x489;
      *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c359;
      _Var19 = runtime::runtime_growslice((unsafe_Pointer)0x0,newLen,0,newLen,&uint8___Uint8_type);
      *(uint8 **)((int)register0x00000020 + -0x80) = _Var19.array;
      *(int *)((int)register0x00000020 + -0xd0) = _Var19.len;
      *(int *)((int)register0x00000020 + -200) = _Var19.cap;
      _context = (struct___F_uintptr__X0_net_Conn__X1__tunnel_Stats__X2__tunnel_muxPC__X3__tunnel_Config__X4__tunnel_receiveQueue__X5_chan_tunnel_packet__
                  *)(*(int *)((int)register0x00000020 + -0xe0) -
                    *(int *)((int)register0x00000020 + -0x30));
      *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c38b;
      runtime::runtime_memmove
                (_Var19.array + (int)_context,*(undefined8 *)((int)register0x00000020 + -0x38));
      iVar10 = *(int *)((int)register0x00000020 + -0xd0);
      if (iVar10 != 0) {
        pbVar4 = *(byte **)((int)register0x00000020 + -0x80);
        bVar2 = *pbVar4;
        if (bVar2 < 3) {
          if (bVar2 == 1) {
            prVar5 = *(runtime_hchan **)(*(int *)((int)register0x00000020 + -0x98) + 0x18);
            *(byte **)((int)register0x00000020 + -0x38) =
                 pbVar4 + ((dword)(-(*(int *)((int)register0x00000020 + -200) + -1) >> 0x3f) & 1);
            *(int *)((int)register0x00000020 + -0x30) = iVar10 + -1;
            *(int *)((int)register0x00000020 + -0x28) =
                 *(int *)((int)register0x00000020 + -200) + -1;
            *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c5b6;
            bVar7 = runtime::runtime_selectnbsend
                              (prVar5,(undefined1 *)((int)register0x00000020 + -0x38));
            if (bVar7) {
              prVar5 = *(runtime_hchan **)(*(int *)((int)register0x00000020 + -0x98) + 0x18);
              *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c5f6;
              uVar9 = runtime::runtime_chanlen(prVar5);
              iVar10 = *(int *)((int)register0x00000020 + -0xa8);
              uVar12 = *(uint *)(iVar10 + 0xd0);
              while (uVar12 < uVar9) {
                LOCK();
                bVar15 = uVar12 == *(uint *)(iVar10 + 0xd0);
                if (bVar15) {
                  *(uint *)(iVar10 + 0xd0) = uVar9;
                }
                UNLOCK();
                if (bVar15) break;
LAB_0071c825:
                uVar12 = *(uint *)(iVar10 + 0xd0);
              }
            }
            else {
              iVar10 = *(int *)((int)register0x00000020 + -0xa8);
              LOCK();
              piVar1 = (int *)(iVar10 + 0x2d0);
              *piVar1 = *piVar1 + 1;
              UNLOCK();
              LOCK();
              piVar1 = (int *)(iVar10 + 0x50);
              *piVar1 = *piVar1 + 1;
              UNLOCK();
            }
          }
          else if (bVar2 == 2) {
            iVar11 = *(int *)((int)register0x00000020 + -200) + -1;
            *(int *)((int)register0x00000020 + -0xb0) = iVar11;
            *(byte **)((int)register0x00000020 + -0x20) = pbVar4 + ((dword)(-iVar11 >> 0x3f) & 1);
            *(byte **)((int)register0x00000020 + -0x38) = pbVar4 + ((dword)(-iVar11 >> 0x3f) & 1);
            *(int *)((int)register0x00000020 + -0xb8) = iVar10 + -1;
            *(int *)((int)register0x00000020 + -0x30) = iVar10 + -1;
            *(int *)((int)register0x00000020 + -0x28) = iVar11;
            *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c434;
            uVar6 = pxcloud_next_internal_tunnel_classifyLane();
            if ((extraout_BL == '\0') ||
               (*(int *)(*(int *)((int)register0x00000020 + -0x10) + 0x70) <
                *(int *)((int)register0x00000020 + -0xb8))) {
              LOCK();
              *(int *)(*(int *)((int)register0x00000020 + -0xa8) + 0x2e0) =
                   *(int *)(*(int *)((int)register0x00000020 + -0xa8) + 0x2e0) + 1;
              UNLOCK();
            }
            else {
              *(undefined1 *)((int)register0x00000020 + -0xe1) = uVar6;
              *(undefined8 *)((int)register0x00000020 + -0x38) =
                   *(undefined8 *)((int)register0x00000020 + -0x20);
              *(int *)((int)register0x00000020 + -0x30) = *(int *)((int)register0x00000020 + -0xb8);
              *(undefined8 *)((int)register0x00000020 + -0x28) =
                   *(undefined8 *)((int)register0x00000020 + -0xb0);
              *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c487;
              tVar20 = time::time_Now();
              *(undefined8 *)((int)register0x00000020 + -0x78) = uVar16;
              *(undefined8 *)((int)register0x00000020 + -0x70) = uVar17;
              *(undefined8 *)((int)register0x00000020 + -0x68) = uVar16;
              *(undefined8 *)((int)register0x00000020 + -0x60) = uVar17;
              *(undefined8 *)((int)register0x00000020 + -0x58) = uVar16;
              *(undefined8 *)((int)register0x00000020 + -0x50) = uVar17;
              *(undefined8 *)((int)register0x00000020 + -0x48) = uVar16;
              *(undefined8 *)((int)register0x00000020 + -0x40) = uVar17;
              *(undefined8 *)((int)register0x00000020 + -0x78) =
                   *(undefined8 *)((int)register0x00000020 + -0x38);
              *(undefined8 *)((int)register0x00000020 + -0x70) =
                   *(undefined8 *)((int)register0x00000020 + -0x30);
              *(undefined8 *)((int)register0x00000020 + -0x68) =
                   *(undefined8 *)((int)register0x00000020 + -0x28);
              *(uint64 *)((int)register0x00000020 + -0x60) = tVar20.wall;
              *(int64 *)((int)register0x00000020 + -0x58) = tVar20.ext;
              *(time_Location **)((int)register0x00000020 + -0x50) = tVar20.loc;
              *(undefined1 *)((int)register0x00000020 + -0x40) =
                   *(undefined1 *)((int)register0x00000020 + -0xe1);
              *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c534;
              pxcloud_next_internal_tunnel___receiveQueue__put
                        (*(pxcloud_next_internal_tunnel_receiveQueue **)
                          ((int)register0x00000020 + -0xa0));
            }
          }
          else {
code_r0x0071c7e9:
            LOCK();
            *(int *)(*(int *)((int)register0x00000020 + -0xa8) + 0x2e0) =
                 *(int *)(*(int *)((int)register0x00000020 + -0xa8) + 0x2e0) + 1;
            UNLOCK();
          }
        }
        else if (bVar2 == 3) {
          if (*(int *)((int)register0x00000020 + -0xe0) == 9) {
            *pbVar4 = 4;
            *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c632;
            tVar20 = time::time_Now();
            *(undefined8 *)((int)register0x00000020 + -0x78) = uVar16;
            *(undefined8 *)((int)register0x00000020 + -0x70) = uVar17;
            *(undefined8 *)((int)register0x00000020 + -0x68) = uVar16;
            *(undefined8 *)((int)register0x00000020 + -0x60) = uVar17;
            *(undefined8 *)((int)register0x00000020 + -0x58) = uVar16;
            *(undefined8 *)((int)register0x00000020 + -0x50) = uVar17;
            *(undefined8 *)((int)register0x00000020 + -0x48) = uVar16;
            *(undefined8 *)((int)register0x00000020 + -0x40) = uVar17;
            *(undefined8 *)((int)register0x00000020 + -0x78) =
                 *(undefined8 *)((int)register0x00000020 + -0x80);
            *(undefined8 *)((int)register0x00000020 + -0x70) =
                 *(undefined8 *)((int)register0x00000020 + -0xd0);
            *(undefined8 *)((int)register0x00000020 + -0x68) =
                 *(undefined8 *)((int)register0x00000020 + -200);
            *(uint64 *)((int)register0x00000020 + -0x60) = tVar20.wall;
            *(int64 *)((int)register0x00000020 + -0x58) = tVar20.ext;
            *(time_Location **)((int)register0x00000020 + -0x50) = tVar20.loc;
            *(undefined8 *)((int)register0x00000020 + -0x140) =
                 *(undefined8 *)((int)register0x00000020 + -0xa8);
            *(undefined8 *)((int)register0x00000020 + -0x138) = 3;
            *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c6e5;
            pxcloud_next_internal_tunnel_enqueue
                      (*(undefined8 *)((int)register0x00000020 + -0x88),
                       *(undefined8 *)((int)register0x00000020 + -0x78),
                       *(undefined8 *)((int)register0x00000020 + -0x70),
                       *(undefined8 *)((int)register0x00000020 + -200),tVar20.wall,tVar20.ext,
                       tVar20.loc,*(undefined8 *)((int)register0x00000020 + -0x48),
                       *(undefined1 *)((int)register0x00000020 + -0x40));
          }
        }
        else {
          if (bVar2 != 4) goto code_r0x0071c7e9;
          if (*(int *)((int)register0x00000020 + -0xe0) == 9) {
            dVar8 = (dword)(-(*(int *)((int)register0x00000020 + -200) + -1) >> 0x3f) & 1;
            *(byte **)((int)register0x00000020 + -0x38) = pbVar4 + dVar8;
            *(uint *)((int)register0x00000020 + -0x30) = iVar10 - 1U;
            *(int *)((int)register0x00000020 + -0x28) =
                 *(int *)((int)register0x00000020 + -200) + -1;
            if (iVar10 - 1U < 8) {
              *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c825;
              runtime::runtime_panicBounds();
              iVar10 = extraout_RCX_01;
              uVar9 = extraout_RBX_01;
              goto LAB_0071c825;
            }
            *(undefined8 *)((int)register0x00000020 + -0xc0) = *(undefined8 *)(pbVar4 + dVar8);
            *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c765;
            tVar20 = time::time_Now();
            iVar10 = tVar20.ext;
            if ((int)tVar20.wall < 0) {
              iVar10 = ((tVar20.wall & 0x7fffffffffffffff) >> 0x1e) + 0xdd7b17f80;
            }
            uVar9 = *(uint *)((int)register0x00000020 + -0xc0);
            iVar10 = ((int)(sdword)((dword)tVar20.wall & 0x3fffffff) + iVar10 * 1000000000) -
                     (uVar9 >> 0x38 | (uVar9 & 0xff000000000000) >> 0x28 |
                      (uVar9 & 0xff0000000000) >> 0x18 | (uVar9 & 0xff00000000) >> 8 |
                      (uVar9 & 0xff000000) << 8 | (uVar9 & 0xff0000) << 0x18 |
                      (uVar9 & 0xff00) << 0x28 | uVar9 << 0x38);
            if (iVar10 + 0xa1b203eb3d19ffffU < 5999999999) {
              LOCK();
              *(int *)(*(int *)((int)register0x00000020 + -0xa8) + 0x2f0) =
                   iVar10 + -0x5e4dfc14c2e60000;
              UNLOCK();
            }
          }
        }
        goto LAB_0071c26d;
      }
      *(undefined8 *)((int)register0x00000020 + -0x148) = 0x71c851;
      runtime::runtime_panicBounds();
    }
    *(undefined8 *)(puVar13 + -8) = 0x71c857;
    runtime::runtime_morestack();
    register0x00000020 = (BADSPACEBASE *)puVar13;
    unaff_RBP = puVar14;
  } while( true );
}

